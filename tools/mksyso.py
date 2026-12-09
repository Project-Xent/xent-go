import argparse
import glob
import os
import re
import shutil
import struct
import subprocess
import tempfile
from dataclasses import dataclass, field


IMAGE_SCN_CNT_CODE = 0x00000020
IMAGE_SCN_CNT_INITIALIZED_DATA = 0x00000040
IMAGE_SCN_CNT_UNINITIALIZED_DATA = 0x00000080
IMAGE_SCN_LNK_COMDAT = 0x00001000
IMAGE_SCN_MEM_DISCARDABLE = 0x02000000
IMAGE_SCN_MEM_EXECUTE = 0x20000000
IMAGE_SCN_MEM_READ = 0x40000000
IMAGE_SCN_MEM_WRITE = 0x80000000

CANON_TEXT = IMAGE_SCN_CNT_CODE | IMAGE_SCN_MEM_EXECUTE | IMAGE_SCN_MEM_READ
CANON_RDATA = IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ
CANON_DATA = IMAGE_SCN_CNT_INITIALIZED_DATA | IMAGE_SCN_MEM_READ | IMAGE_SCN_MEM_WRITE
CANON_BSS = IMAGE_SCN_CNT_UNINITIALIZED_DATA | IMAGE_SCN_MEM_READ | IMAGE_SCN_MEM_WRITE

SYM_CLASS_NULL = 0
SYM_CLASS_EXTERNAL = 2
SYM_CLASS_STATIC = 3
SYM_CLASS_LABEL = 6

AMD64_RELOCS = {1, 2, 3, 4}  # ADDR64, ADDR32, ADDR32NB, REL32
ARM64_RELOCS = {1, 2, 3, 4, 6, 7, 14}  # ADDR32, ADDR32NB, BRANCH26, PAGEBASE_REL21, PAGEOFFSET_12A, PAGEOFFSET_12L, ADDR64

SYS_LIBS = [
    "libuuid.a",
    "libuser32.a",
    "libgdi32.a",
    "libdcomp.a",
    "libd2d1.a",
    "libd3d11.a",
    "libdxgi.a",
    "libdwrite.a",
    "libdwmapi.a",
    "libole32.a",
    "liboleaut32.a",
    "libuxtheme.a",
    "libimm32.a",
    "libadvapi32.a",
    "libshell32.a",
    "libcoremessaging.a",
    "libuiautomationcore.a",
    "libruntimeobject.a",
    "libwindowscodecs.a",
    "libkernel32.a",
    "libucrtbase.a",
    "libmingwex.a",
    "libntdll.a",
]


@dataclass
class Reloc:
    va: int
    sym_idx: int
    rtype: int


@dataclass
class Symbol:
    name: str
    value: int
    sec_num: int  # 1-based; 0 = external/common; <0 = special
    stype: int
    sclass: int
    naux: int
    comdat_sel: int = 0
    is_sec_sym: bool = False


@dataclass
class Section:
    name: str
    size: int
    data: bytes
    chars: int
    align: int
    relocs: list[Reloc] = field(default_factory=list)
    comdat_sel: int = 0
    comdat_key: str = ""
    drop: bool = False


@dataclass
class CoffObj:
    tag: str
    machine: int
    sections: list[Section]
    symbols: list[Symbol]
    ext_defs: dict[str, int] = field(default_factory=dict)  # name -> 1-based sec_num (>0)
    commons: dict[str, int] = field(default_factory=dict)   # name -> size
    undefs: set[str] = field(default_factory=set)
    has_weak: bool = False


def decode_cstr(buf: bytes, off: int) -> str:
    end = buf.find(b"\x00", off)
    if end < 0:
        end = len(buf)
    return buf[off:end].decode("latin1")


def coff_align(chars: int) -> int:
    bits = (chars >> 20) & 0xF
    return (1 << (bits - 1)) if bits > 0 else 1


def canon_chars(chars: int, name: str) -> tuple[str, int] | None:
    if chars & IMAGE_SCN_MEM_DISCARDABLE:
        return None
    if name.startswith((".pdata", ".xdata", ".tls", ".debug", ".llvm_addrsig", ".eh_frame", ".drectve", ".idata", ".obj.")):
        return None
    masked = chars & (
        IMAGE_SCN_CNT_CODE
        | IMAGE_SCN_CNT_INITIALIZED_DATA
        | IMAGE_SCN_CNT_UNINITIALIZED_DATA
        | IMAGE_SCN_MEM_READ
        | IMAGE_SCN_MEM_WRITE
        | IMAGE_SCN_MEM_EXECUTE
    )
    if masked == CANON_TEXT:
        return "t", CANON_TEXT
    if masked == CANON_RDATA:
        return "r", CANON_RDATA
    if masked == CANON_DATA:
        return "d", CANON_DATA
    if masked == CANON_BSS:
        return "b", CANON_BSS
    if masked == 0:
        return None
    raise RuntimeError(f"Unexpected section flags {chars:#x} for {name}")


def parse_coff(body: bytes, want_mach: int, tag: str) -> CoffObj | None:
    if len(body) < 20:
        return None
    mach, nsec, _, symptr, nsym, opthdr, _ = struct.unpack_from("<HHIIIHH", body, 0)
    if mach != want_mach:
        return None
    strtab_off = symptr + nsym * 18
    strtab = body[strtab_off:] if strtab_off <= len(body) else b""

    def read_name(raw8: bytes) -> str:
        if raw8[:4] == b"\x00\x00\x00\x00":
            so = struct.unpack_from("<I", raw8, 4)[0]
            return decode_cstr(strtab, so)
        if raw8.startswith(b"/") and raw8[1:].rstrip(b"\x00").isdigit():
            so = int(raw8[1:].rstrip(b"\x00"))
            return decode_cstr(strtab, so)
        return raw8.split(b"\x00", 1)[0].decode("latin1")

    sections: list[Section] = []
    sec_off_base = 20 + opthdr
    for i in range(nsec):
        off = sec_off_base + i * 40
        raw_name, vsize, va, raw_sz, raw_ptr, rel_ptr, _, nreloc, _, chars = struct.unpack_from("<8sIIIIIIHHI", body, off)
        sname = read_name(raw_name)
        if sname.startswith(".idata"):
            return None
        if nreloc == 0xFFFF and (chars & 0x01000000):
            raise RuntimeError(f"{tag}:{sname} uses NRELOC_OVFL")
        is_bss = (chars & IMAGE_SCN_CNT_UNINITIALIZED_DATA) != 0 and raw_ptr == 0
        sdata = b"" if is_bss else body[raw_ptr : raw_ptr + raw_sz]
        relocs = []
        for r in range(nreloc):
            rva, rsym, rtype = struct.unpack_from("<IIH", body, rel_ptr + r * 10)
            relocs.append(Reloc(rva, rsym, rtype))
        sections.append(
            Section(
                name=sname,
                size=vsize if is_bss and vsize > raw_sz else (len(sdata) if not is_bss else raw_sz),
                data=sdata,
                chars=chars,
                align=coff_align(chars),
                relocs=relocs,
            )
        )

    symbols: list[Symbol | None] = [None] * nsym
    ext_defs: dict[str, int] = {}
    commons: dict[str, int] = {}
    undefs: set[str] = set()
    has_weak = False
    i = 0
    while i < nsym:
        off = symptr + i * 18
        raw_n = body[off : off + 8]
        val, secnum, stype, sclass, naux = struct.unpack_from("<IhHBB", body, off + 8)
        name = decode_cstr(strtab, struct.unpack_from("<I", raw_n, 4)[0]) if raw_n[:4] == b"\x00\x00\x00\x00" else raw_n.split(b"\x00", 1)[0].decode("latin1")
        is_sec = sclass == SYM_CLASS_STATIC and stype == 0 and name.startswith(".") and secnum > 0
        comdat_sel = 0
        if is_sec and naux > 0:
            aux_off = off + 18
            comdat_sel = body[aux_off + 14]
            if 1 <= secnum <= len(sections):
                sections[secnum - 1].comdat_sel = comdat_sel
        if sclass == 105:
            has_weak = True
        sym = Symbol(name=name, value=val, sec_num=secnum, stype=stype, sclass=sclass, naux=naux, comdat_sel=comdat_sel, is_sec_sym=is_sec)
        symbols[i] = sym
        if sclass == SYM_CLASS_EXTERNAL:
            if secnum > 0:
                ext_defs[name] = secnum
                if secnum <= len(sections) and (sections[secnum - 1].chars & IMAGE_SCN_LNK_COMDAT) and not sections[secnum - 1].comdat_key:
                    sections[secnum - 1].comdat_key = name
            elif secnum == 0 and val > 0:
                commons[name] = val
            elif secnum == 0:
                undefs.add(name)
        i += 1 + naux

    for sec in sections:
        if canon_chars(sec.chars, sec.name) is None:
            sec.drop = True

    return CoffObj(tag=tag, machine=want_mach, sections=sections, symbols=symbols, ext_defs=ext_defs, commons=commons, undefs=undefs, has_weak=has_weak)


def iter_ar(path: str):
    with open(path, "rb") as f:
        data = f.read()
    if data[:8] != b"!<arch>\n":
        raise RuntimeError(f"Invalid archive header: {path}")
    pos = 8
    longnames = b""
    while pos + 60 <= len(data):
        if pos % 2:
            pos += 1
        if pos + 60 > len(data):
            break
        hdr = data[pos : pos + 60]
        raw_name = hdr[:16].decode("latin1").strip()
        size = int(hdr[48:58].decode("latin1").strip())
        body = data[pos + 60 : pos + 60 + size]
        pos += 60 + size
        if raw_name in ("/", "/SYM64/"):
            continue
        if raw_name == "//":
            longnames = body
            continue
        mname = raw_name
        if raw_name.startswith("/") and raw_name[1:].rstrip("/").isdigit():
            off = int(raw_name[1:].rstrip("/"))
            end = longnames.find(b"/\n", off)
            if end < 0:
                end = longnames.find(b"\x00", off)
            mname = longnames[off:end].decode("latin1")
        yield mname, body


def scan_inputs(shim_obj_path: str, dist_lib_dir: str, sys_lib_dir: str, builtins_path: str, mach: int):
    dll_code: dict[str, tuple[str, str]] = {}
    dll_imp_only: dict[str, tuple[str, str]] = {}
    objs: list[CoffObj] = []
    providers: dict[str, list[int]] = {}

    with open(shim_obj_path, "rb") as f:
        shim_obj = parse_coff(f.read(), mach, os.path.basename(shim_obj_path))
    assert shim_obj is not None
    objs.append(shim_obj)
    for d in shim_obj.ext_defs:
        providers.setdefault(d, []).append(0)

    ar_paths = [os.path.join(dist_lib_dir, "libxent.a")] + [os.path.join(sys_lib_dir, l) for l in SYS_LIBS] + [builtins_path]
    for ap in ar_paths:
        aname = os.path.basename(ap)
        for mname, body in iter_ar(ap):
            if len(body) >= 20 and struct.unpack_from("<HH", body, 0) == (0, 0xFFFF):
                flags = struct.unpack_from("<H", body, 18)[0]
                imp_type = flags & 3
                name_type = (flags >> 2) & 7
                parts = body[20:].split(b"\x00")
                local_sym = parts[0].decode("latin1")
                dll = parts[1].decode("latin1")
                remote_sym = parts[2].decode("latin1") if (name_type == 4 and len(parts) > 2 and parts[2]) else local_sym
                if name_type in (1, 4):
                    if imp_type == 0:
                        dll_code.setdefault(local_sym, (remote_sym, dll))
                    else:
                        dll_imp_only.setdefault(local_sym, (remote_sym, dll))
                continue
            obj = parse_coff(body, mach, f"{aname}:{mname}")
            if obj is None:
                continue
            idx = len(objs)
            objs.append(obj)
            for d in obj.ext_defs:
                providers.setdefault(d, []).append(idx)
            for c in obj.commons:
                providers.setdefault(c, []).append(idx)

    return objs, providers, dll_code, dll_imp_only


def demand_pull(objs: list[CoffObj], providers: dict[str, list[int]], dll_code: dict[str, tuple[str, str]], dll_imp_only: dict[str, tuple[str, str]]):
    pulled = [0]
    pulled_set = {0}
    defined: set[str] = set(objs[0].ext_defs) | set(objs[0].commons)
    needed: set[str] = set(objs[0].undefs)

    def is_dll_satisfied(sym: str) -> bool:
        if sym.startswith("__imp_"):
            base = sym[6:]
            return base in dll_code or base in dll_imp_only
        return sym in dll_code

    changed = True
    while changed:
        changed = False
        for sym in sorted(needed - defined):
            if is_dll_satisfied(sym):
                continue
            cands = providers.get(sym, [])
            if not cands:
                continue
            pick = cands[0]
            if pick not in pulled_set:
                pulled_set.add(pick)
                pulled.append(pick)
                o = objs[pick]
                if o.has_weak:
                    raise RuntimeError(f"Unsupported weak external symbol in pulled object {o.tag}")
                for s in o.sections:
                    if s.name.startswith((".tls", ".CRT")):
                        raise RuntimeError(f"Forbidden section {s.name} in pulled object {o.tag}")
                defined |= set(o.ext_defs) | set(o.commons)
                needed |= o.undefs
                changed = True

    missing = [s for s in sorted(needed - defined) if not is_dll_satisfied(s)]
    if missing:
        raise RuntimeError(f"Unresolved symbols: {missing}")
    return pulled


def build_merged_syso(goarch: str, objs: list[CoffObj], pulled: list[int], dll_code: dict[str, tuple[str, str]], dll_imp_only: dict[str, tuple[str, str]]):
    # Global symbol provider resolution among pulled objects (first COMDAT wins)
    ext_owner: dict[str, tuple[int, int]] = {}  # sym -> (obj_idx, 1-based sec_num)
    common_sizes: dict[str, int] = {}
    dropped_comdats: set[tuple[int, int]] = set()

    for oid in pulled:
        o = objs[oid]
        for sidx, sec in enumerate(o.sections):
            if sec.drop:
                continue
            if sec.chars & IMAGE_SCN_LNK_COMDAT:
                key = sec.comdat_key
                if key and key in ext_owner:
                    dropped_comdats.add((oid, sidx + 1))
        for sym, snum in o.ext_defs.items():
            if (oid, snum) in dropped_comdats or o.sections[snum - 1].drop:
                continue
            if sym not in ext_owner:
                ext_owner[sym] = (oid, snum)
        for sym, sz in o.commons.items():
            if sym not in ext_owner:
                common_sizes[sym] = max(common_sizes.get(sym, 0), sz)

    if "gx_call" not in ext_owner:
        raise RuntimeError("Missing entry symbol gx_call")

    # Section-level reachability GC from gx_call
    reach_secs: set[tuple[int, int]] = {ext_owner["gx_call"]}
    reach_commons: set[str] = set()
    reach_undefs: set[str] = set()
    queue = [ext_owner["gx_call"]]
    while queue:
        oid, snum = queue.pop()
        o = objs[oid]
        sec = o.sections[snum - 1]
        for rel in sec.relocs:
            rsym = o.symbols[rel.sym_idx]
            assert rsym is not None
            if rsym.sclass == SYM_CLASS_EXTERNAL and rsym.name in ext_owner:
                target = ext_owner[rsym.name]
                if target not in reach_secs:
                    reach_secs.add(target)
                    queue.append(target)
            elif rsym.sclass == SYM_CLASS_EXTERNAL and rsym.name in common_sizes:
                reach_commons.add(rsym.name)
            elif rsym.sclass == SYM_CLASS_EXTERNAL:
                reach_undefs.add(rsym.name)
            elif rsym.sec_num > 0:
                if (oid, rsym.sec_num) in dropped_comdats:
                    raise RuntimeError(f"Reloc references dropped comdat locally in {o.tag}:{sec.name}")
                target = (oid, rsym.sec_num)
                if target not in reach_secs:
                    reach_secs.add(target)
                    queue.append(target)

    # Emit ordered kept sections
    kept_list = sorted(reach_secs, key=lambda x: (pulled.index(x[0]), x[1]))
    total_secs = len(kept_list) + len(reach_commons)
    if total_secs >= 32767:
        raise RuntimeError(f"Too many sections ({total_secs}) for COFF int16 limit")

    out_sec_map: dict[tuple[int, int], int] = {}  # (oid, 1-based snum) -> 1-based out_sec
    sec_counters = {"t": 0, "r": 0, "d": 0, "b": 0}
    out_secs: list[dict] = []

    for oid, snum in kept_list:
        sec = objs[oid].sections[snum - 1]
        kind_chars = canon_chars(sec.chars, sec.name)
        assert kind_chars is not None, f"Reached dropped section {objs[oid].tag}:{sec.name}"
        prefix, cflags = kind_chars
        sec_counters[prefix] += 1
        sname = f".{prefix}{sec_counters[prefix]:05d}"
        is_bss = cflags == CANON_BSS
        sz = sec.size
        data = b"" if is_bss else sec.data
        if prefix in ("r", "d", "b") and sec.align > 1:
            req = min(sec.align, 32)
            padded = ((sz + req - 1) // req) * req if sz > 0 else req
            if padded > sz:
                if not is_bss:
                    data = data + b"\x00" * (padded - len(data))
                sz = padded
        out_idx = len(out_secs) + 1
        out_sec_map[(oid, snum)] = out_idx
        out_secs.append({"name": sname, "size": sz, "data": data, "chars": cflags, "relocs": [], "oid": oid, "in_snum": snum, "prefix": prefix})

    # Synthetic .bss sections for COMMON externals
    common_sec_map: dict[str, int] = {}
    for cname in sorted(reach_commons):
        sec_counters["b"] += 1
        sname = f".b{sec_counters['b']:05d}"
        sz = max(((common_sizes[cname] + 15) // 16) * 16, 16)
        out_idx = len(out_secs) + 1
        common_sec_map[cname] = out_idx
        out_secs.append({"name": sname, "size": sz, "data": b"", "chars": CANON_BSS, "relocs": [], "oid": -1, "in_snum": -1, "prefix": "b"})

    # Build output symbol table
    bare_stubs = sorted(u for u in reach_undefs if not u.startswith("__imp_"))
    all_imps_needed: set[str] = set()
    for u in reach_undefs:
        if u.startswith("__imp_"):
            all_imps_needed.add(u)
        else:
            all_imps_needed.add(f"__imp_{u}")

    mach = objs[0].machine
    stub_secs: dict[str, int] = {}
    for bname in bare_stubs:
        sec_counters["t"] += 1
        sname = f".t{sec_counters['t']:05d}"
        out_idx = len(out_secs) + 1
        stub_secs[bname] = out_idx
        if mach == 0xAA64:
            sdata = struct.pack("<III", 0x90000010, 0xF9400210, 0xD61F0200)
        else:
            sdata = b"\xff\x25\x00\x00\x00\x00"
        out_secs.append({"name": sname, "size": len(sdata), "data": sdata, "chars": CANON_TEXT, "relocs": [], "oid": -2, "in_snum": -1, "prefix": "t", "stub_target": f"__imp_{bname}"})

    out_syms: list[tuple[str, int, int, int, int]] = []  # (name, val, sec_1based, stype, sclass)
    sec_sym_idx: dict[int, int] = {}
    for osec_num in range(1, len(out_secs) + 1):
        sec_sym_idx[osec_num] = len(out_syms)
        out_syms.append((out_secs[osec_num - 1]["name"], 0, osec_num, 0, SYM_CLASS_STATIC))

    in_sym_to_out: dict[tuple[int, int], int] = {}
    ext_sym_idx: dict[str, int] = {}

    for sym_name in sorted(ext_owner):
        oid, snum = ext_owner[sym_name]
        if (oid, snum) not in out_sec_map:
            continue
        o = objs[oid]
        # Find the input Symbol entry to get Value/Type
        val, stype = 0, 0
        for s in o.symbols:
            if s and s.sclass == SYM_CLASS_EXTERNAL and s.name == sym_name and s.sec_num == snum:
                val, stype = s.value, s.stype
                break
        ext_sym_idx[sym_name] = len(out_syms)
        out_syms.append((sym_name, val, out_sec_map[(oid, snum)], stype, SYM_CLASS_EXTERNAL))

    for cname in sorted(reach_commons):
        ext_sym_idx[cname] = len(out_syms)
        out_syms.append((cname, 0, common_sec_map[cname], 0, SYM_CLASS_EXTERNAL))

    for bname in bare_stubs:
        ext_sym_idx[bname] = len(out_syms)
        out_syms.append((bname, 0, stub_secs[bname], 0x20, SYM_CLASS_EXTERNAL))

    dynamic_imports: set[tuple[str, str, str]] = set()
    for uname in sorted(all_imps_needed):
        base = uname[6:]
        ext_sym_idx[uname] = len(out_syms)
        out_syms.append((uname, 0, 0, 0, SYM_CLASS_EXTERNAL))
        if uname in reach_undefs and base not in bare_stubs:
            entry = dll_code.get(base) or dll_imp_only.get(base)
        else:
            entry = dll_code.get(base)
        if entry is None:
            raise RuntimeError(f"Unmapped import symbol {uname}")
        remote, dll = entry
        dynamic_imports.add((uname, remote, dll.lower()))

    for oid, snum in kept_list:
        o = objs[oid]
        osec = out_sec_map[(oid, snum)]
        for sidx, sym in enumerate(o.symbols):
            if sym is None or sym.sec_num != snum:
                continue
            if sym.is_sec_sym:
                if sym.value != 0:
                    raise RuntimeError(f"Non-zero section symbol value {sym.value} in {o.tag}")
                in_sym_to_out[(oid, sidx)] = sec_sym_idx[osec]
            elif sym.sclass in (SYM_CLASS_NULL, SYM_CLASS_STATIC, SYM_CLASS_LABEL):
                lname = f"l{oid}_{sidx}"
                in_sym_to_out[(oid, sidx)] = len(out_syms)
                out_syms.append((lname, sym.value, osec, sym.stype, SYM_CLASS_STATIC))

    # Build relocations & verify safety
    for osec_info in out_secs:
        oid = osec_info["oid"]
        snum = osec_info["in_snum"]
        if oid == -2:
            imp_idx = ext_sym_idx[osec_info["stub_target"]]
            if mach == 0xAA64:
                osec_info["relocs"].append((0, imp_idx, 4))
                osec_info["relocs"].append((4, imp_idx, 7))
            else:
                osec_info["relocs"].append((2, imp_idx, 4))
            continue
        if oid < 0:
            continue
        sec = objs[oid].sections[snum - 1]
        for rel in sec.relocs:
            rsym = objs[oid].symbols[rel.sym_idx]
            assert rsym is not None
            if rsym.name in ext_owner and rsym.sclass == SYM_CLASS_EXTERNAL:
                out_idx = ext_sym_idx[rsym.name]
            elif rsym.sclass == SYM_CLASS_EXTERNAL:
                out_idx = ext_sym_idx[rsym.name]
            else:
                out_idx = in_sym_to_out[(oid, rel.sym_idx)]

            # Verify imp-only data imports or ARM64 relocation encoding
            if rsym.sclass == SYM_CLASS_EXTERNAL and not rsym.name.startswith("__imp_") and rsym.name in dll_imp_only and rsym.name not in dll_code:
                raise RuntimeError(f"Non-__imp_ ref to data/alias import {rsym.name} in {objs[oid].tag}:{sec.name}")
            if rsym.sclass == SYM_CLASS_EXTERNAL and rsym.name in reach_undefs and osec_info["prefix"] != "t":
                if not rsym.name.startswith("__imp_"):
                    raise RuntimeError(f"Non-text reloc to DLL import {rsym.name} in {objs[oid].tag}:{sec.name}")
            if mach == 0xAA64:
                # 1=ADDR32, 2=ADDR32NB, 3=BRANCH26, 4=PAGEBASE_REL21, 6=PAGEOFFSET_12A, 7=PAGEOFFSET_12L, 14=ADDR64
                if rel.rtype not in ARM64_RELOCS:
                    raise RuntimeError(f"Unsupported ARM64 reloc {rel.rtype} in {objs[oid].tag}:{sec.name}")
                if rel.rtype in (4, 6, 7):
                    insn = struct.unpack_from("<I", osec_info["data"], rel.va)[0]
                    ok = (
                        (rel.rtype == 4 and ((insn >> 24) & 0x9F) == 0x90)
                        or (rel.rtype == 6 and ((insn >> 24) & 0x9F) == 0x91)
                        or (rel.rtype == 7 and ((insn >> 24) & 0x3B) == 0x39)
                    )
                    if not ok:
                        raise RuntimeError(f"Unsupported ARM64 PCREL insn {insn:#x} for reloc {rel.rtype} in {objs[oid].tag}:{sec.name}")
            else:
                if rel.rtype not in AMD64_RELOCS:
                    raise RuntimeError(f"Unsupported AMD64 reloc {rel.rtype} in {objs[oid].tag}:{sec.name}")

            osec_info["relocs"].append((rel.va, out_idx, rel.rtype))

    # Serialize COFF object
    nsec = len(out_secs)
    if len(out_syms) > 0xFFFFFFFF:
        raise RuntimeError("Too many symbols")
    raw_offset = 20 + nsec * 40
    sec_headers = bytearray()
    raw_blob = bytearray()
    for s in out_secs:
        data = s["data"]
        relocs = s["relocs"]
        if len(relocs) >= 65535:
            raise RuntimeError(f"Section {s['name']} has >= 65535 relocs")
        ptr_raw = (raw_offset + len(raw_blob)) if (data and s["chars"] != CANON_BSS) else 0
        if data and s["chars"] != CANON_BSS:
            raw_blob.extend(data)
            if len(raw_blob) % 4:
                raw_blob.extend(b"\x00" * (4 - len(raw_blob) % 4))
        ptr_rel = (raw_offset + len(raw_blob)) if relocs else 0
        for va, sym_idx, rtype in relocs:
            raw_blob.extend(struct.pack("<IIH", va, sym_idx, rtype))
        sec_headers.extend(
            struct.pack(
                "<8sIIIIIIHHI",
                s["name"].encode("ascii"),
                0,
                0,
                s["size"],
                ptr_raw,
                ptr_rel,
                0,
                len(relocs),
                0,
                s["chars"],
            )
        )

    symtab_ptr = raw_offset + len(raw_blob)
    strtab = bytearray(b"\x00\x00\x00\x00")
    sym_blob = bytearray()
    for name, val, snum, stype, sclass in out_syms:
        nb = name.encode("latin1")
        if len(nb) <= 8:
            raw8 = nb.ljust(8, b"\x00")
        else:
            soff = len(strtab)
            strtab.extend(nb + b"\x00")
            raw8 = struct.pack("<II", 0, soff)
        sym_blob.extend(struct.pack("<8sIhHBB", raw8, val, snum, stype, sclass, 0))
    struct.pack_into("<I", strtab, 0, len(strtab))

    coff_hdr = struct.pack("<HHIIIHH", mach, nsec, 0, symtab_ptr, len(out_syms), 0, 0)
    syso_bytes = bytes(coff_hdr + sec_headers + raw_blob + sym_blob + strtab)
    return syso_bytes, sorted(dynamic_imports)


def find_mingw_root() -> str:
    clang = shutil.which("x86_64-w64-mingw32-clang")
    if not clang:
        raise RuntimeError("x86_64-w64-mingw32-clang not found on PATH")
    return os.path.dirname(os.path.dirname(os.path.abspath(clang)))


def find_version(repo_root: str, arg_ver: str) -> str:
    if arg_ver:
        return arg_ver
    if os.environ.get("XENT_VERSION"):
        return os.environ["XENT_VERSION"]
    xmake_lua = os.path.join(repo_root, "..", "fluxent", "xmake.lua")
    with open(xmake_lua, "r", encoding="utf-8") as f:
        m = re.search(r'set_version\(os\.getenv\("XENT_VERSION"\)\s+or\s+"([^"]+)"\)', f.read())
    if not m:
        raise RuntimeError(f"Could not detect version from {xmake_lua}")
    return m.group(1)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--dist", default="")
    parser.add_argument("--version", default="")
    args = parser.parse_args()

    repo_root = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
    dist_root = args.dist or os.environ.get("XENT_DIST") or os.path.join(repo_root, "..", "fluxent", "build", "dist")
    version = find_version(repo_root, args.version)
    mingw_root = find_mingw_root()

    targets = [
        ("amd64", "x86_64-w64-mingw32", "x86_64", "x86_64", 0x8664),
        ("arm64", "aarch64-w64-mingw32", "arm64", "aarch64", 0xAA64),
    ]

    with tempfile.TemporaryDirectory() as tmp:
        for goarch, triple, dist_arch, rt_arch, mach in targets:
            dist_dir = os.path.join(dist_root, f"xent-{version}-{dist_arch}-windows-gnu")
            inc_dir = os.path.join(dist_dir, "include")
            lib_dir = os.path.join(dist_dir, "lib")
            if not os.path.isfile(os.path.join(lib_dir, "libxent.a")):
                raise RuntimeError(f"Missing {os.path.join(lib_dir, 'libxent.a')}")

            rt_matches = glob.glob(os.path.join(mingw_root, "lib", "clang", "*", "lib", "windows", f"libclang_rt.builtins-{rt_arch}.a"))
            if not rt_matches:
                raise RuntimeError(f"Missing libclang_rt.builtins-{rt_arch}.a under {mingw_root}")
            builtins_path = rt_matches[0]
            sys_lib_dir = os.path.join(mingw_root, triple, "lib")

            clang = os.path.join(mingw_root, "bin", f"{triple}-clang.exe")
            shim_obj = os.path.join(tmp, f"shim_{goarch}.o")
            cflags = [
                clang,
                "-c",
                os.path.join(repo_root, "shim.c"),
                "-o",
                shim_obj,
                "-std=c17",
                "-O2",
                "-DNDEBUG",
                "-Wall",
                "-Wextra",
                "-Werror",
                "-ffunction-sections",
                "-fdata-sections",
                "-fno-unwind-tables",
                "-fno-asynchronous-unwind-tables",
                f"-I{inc_dir}",
            ]
            if goarch == "arm64":
                cflags.extend(["-fno-jump-tables", "-Xclang", "-mcmodel=large"])
            subprocess.run(cflags, check=True)

            objs, providers, dll_code, dll_imp_only = scan_inputs(shim_obj, lib_dir, sys_lib_dir, builtins_path, mach)
            pulled = demand_pull(objs, providers, dll_code, dll_imp_only)
            syso_bytes, dyn_imports = build_merged_syso(goarch, objs, pulled, dll_code, dll_imp_only)

            syso_dir = os.path.join(repo_root, "internal", "syso")
            os.makedirs(syso_dir, exist_ok=True)
            syso_path = os.path.join(syso_dir, f"xent_windows_{goarch}.syso")
            with open(syso_path, "wb") as f:
                f.write(syso_bytes)

            imp_path = os.path.join(syso_dir, f"imports_windows_{goarch}.go")
            lines = [
                "// Code generated by tools/mksyso.py; DO NOT EDIT.",
                f"//go:build windows && {goarch} && !dev && !hot",
                "",
                "package syso",
                "",
            ]
            for local_sym, remote_sym, dll in dyn_imports:
                lines.append(f'//go:cgo_import_dynamic {local_sym} {remote_sym} "{dll}"')
            with open(imp_path, "w", encoding="utf-8", newline="\n") as f:
                f.write("\n".join(lines) + "\n")
            subprocess.run(["gofmt", "-w", imp_path], check=True)

            print(
                f"[mksyso] {goarch}: pulled={len(pulled)} syso={len(syso_bytes)}B "
                f"imports={len(dyn_imports)}"
            )


if __name__ == "__main__":
    main()
