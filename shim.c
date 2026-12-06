#include "shim.h"

#include <stdlib.h>
#include <string.h>

extern void       gxFrameTrampoline(uintptr_t rt_handle);
extern uint32_t   gxEventTrampoline(uintptr_t handle, GxEvent *ev);

static XtkNodeRef ref(int kind, uint64_t value) {
	if (kind == XTK_REF_EXISTING) return xtk_ref_existing(( XtkCtrl ) value);
	if (kind == XTK_REF_LOCAL) return xtk_ref_local(( XtkLocalId ) value);
	return xtk_ref_none();
}

static XtkValue scalar_val(int kind, int64_t iv, double dv) {
	XtkValue v = {.kind = ( XtkValueKind ) kind};
	switch (kind) {
	case XTK_VALUE_BOOL     : v.u.b = iv != 0; break;
	case XTK_VALUE_I32      : v.u.i32 = ( int32_t ) iv; break;
	case XTK_VALUE_F32      : v.u.f32 = ( float ) dv; break;
	case XTK_VALUE_F64      : v.u.f64 = dv; break;
	case XTK_VALUE_ENUM     : v.u.u32 = ( uint32_t ) iv; break;
	case XTK_VALUE_COLOR    : v.u.color.rgba = ( uint32_t ) iv; break;
	case XTK_VALUE_RESOURCE : v.u.resource = ( XtkResource ) iv; break;
	default                 : break;
	}
	return v;
}

static XtkValue mk_val(int kind, int64_t iv, double dv, char const *ptr, uint32_t len) {
	if (kind == XTK_VALUE_STRING) {
		return (XtkValue) {
		  .kind     = XTK_VALUE_STRING,
		  .u.string = {.data = ( char * ) ptr, .len = len},
		};
	}
	if (kind == XTK_VALUE_BYTES) {
		return (XtkValue) {
		  .kind    = XTK_VALUE_BYTES,
		  .u.bytes = {.data = ( uint8_t * ) ptr, .len = len},
		};
	}
	return scalar_val(kind, iv, dv);
}

static char const *blob_str(char const *blob, int32_t off) { return (!blob || off < 0) ? NULL : blob + off; }

void               gx_use_module(FluxControlModule const *m) { flux_controls_use(m); }

FluxApp           *gx_app_create(uint16_t const *title, int width, int height, int theme, int backdrop) {
	FluxAppCfg cfg = {
	  .title    = ( wchar_t const * ) title,
	  .width    = width,
	  .height   = height,
	  .theme    = ( FluxThemeMode ) theme,
	  .backdrop = ( FluxBackdropType ) backdrop,
	};
	return flux_app_create(&cfg);
}

XtkHost *gx_app_attachhost(FluxApp *app) { return flux_app_attachhost(app); }

void     gx_app_destroy_all(FluxApp *app, XtkHost *host) {
	if (host) flux_host_destroy(host);
	if (app) flux_app_destroy(app);
}

void        gx_app_setfocus(FluxApp *app, XtkCtrl ctrl) { flux_app_setfocus(app, ctrl); }

static void frame_cb(void *ctx) { gxFrameTrampoline(( uintptr_t ) ctx); }

int         gx_app_run_loop(FluxApp *app, uintptr_t rt_handle) {
	flux_app_onframe(app, frame_cb, ( void * ) rt_handle);
	flux_app_redraw(app);
	int code = flux_app_run(app);
	flux_app_onframe(app, NULL, NULL);
	return code;
}

void        gx_app_redraw_now(FluxApp *app) { flux_app_redraw(app); }

static void redraw_cb(void *ctx) { flux_app_redraw(( FluxApp * ) ctx); }

bool        gx_wake(FluxApp *app) { return app && flux_app_invoke(app, redraw_cb, app); }

XtkScene   *gx_scene_new(XtkHost *host) {
	XtkScene *s = malloc(sizeof(*s));
	if (s) *s = xtk_scene_fromhost(host);
	return s;
}

void    gx_scene_free(XtkScene *s) { free(s); }

XtkCtrl gx_scene_root(XtkScene const *s) { return xtk_scene_root(s); }

XtkTxn *gx_txn_begin(XtkScene *s) {
	XtkTxn *txn = malloc(sizeof(*txn));
	if (txn && xtk_txn_begin(s, txn)) return txn;
	free(txn);
	return NULL;
}

XtkBatchResult *gx_txn_commit(XtkTxn *txn, int32_t *diag3) {
	XtkBatchDiag    d      = {0};
	XtkBatchResult *result = xtk_txn_commit(txn, &d);
	if (diag3) {
		diag3 [0] = ( int32_t ) d.stage;
		diag3 [1] = ( int32_t ) d.error;
		diag3 [2] = ( int32_t ) d.failed_op;
	}
	free(txn);
	return result;
}

void gx_txn_abort(XtkTxn *txn) {
	xtk_txn_abort(txn);
	free(txn);
}

void       gx_batchresult_destroy(XtkBatchResult *r) { xtk_batchresult_destroy(r); }

XtkCtrl    gx_result_ctrl(XtkBatchResult const *r, uint32_t local) { return r->controls [local].control; }

XtkSubId   gx_result_sub(XtkBatchResult const *r, uint32_t token) { return r->subscriptions [token].id; }

XtkLocalId gx_create(
  XtkTxn *txn, uint32_t type, int pk, uint64_t pv, int bk, uint64_t bv, uint32_t count, uint32_t const *ids,
  uint8_t const *kinds, int64_t const *ivals, double const *dvals, char const *blob, uint32_t const *offs,
  uint32_t const *lens
) {
	XtkPropPatch  stack [32];
	XtkPropPatch *patches = count <= 32u ? stack : calloc(count, sizeof(*patches));
	if (!patches) return XTK_LOCAL_INVALID;
	for (uint32_t i = 0; i < count; i++) {
		char const *ptr = blob ? blob + offs [i] : NULL;
		patches [i] = (XtkPropPatch) {.id = ids [i], .value = mk_val(kinds [i], ivals [i], dvals [i], ptr, lens [i])};
	}
	XtkLocalId id = xtk_txn_create(txn, type, ref(pk, pv), ref(bk, bv), patches, count);
	if (patches != stack) free(patches);
	return id;
}

bool gx_set(
  XtkTxn *txn, uint64_t ctrl, uint32_t id, int kind, int64_t iv, double dv, char const *ptr, uint32_t len, uint64_t src,
  uint64_t rev
) {
	XtkChangeStamp stamp = {.source = src, .revision = rev};
	return xtk_txn_set(txn, xtk_ref_existing(ctrl), id, mk_val(kind, iv, dv, ptr, len), stamp);
}

bool gx_drop(XtkTxn *txn, uint64_t ctrl) { return xtk_txn_drop(txn, xtk_ref_existing(ctrl)); }

bool gx_move(XtkTxn *txn, uint64_t parent, int ck, uint64_t cv, int bk, uint64_t bv) {
	return xtk_txn_move(txn, xtk_ref_existing(parent), ref(ck, cv), ref(bk, bv));
}

static void unpack_scalar_payload(GxEvent *out, XtkEventPayload const *p) {
	switch (p->kind) {
	case XTK_EVENT_PAYLOAD_BOOL : out->b = p->u.b; break;
	case XTK_EVENT_PAYLOAD_I32  : out->i1 = p->u.i32; break;
	case XTK_EVENT_PAYLOAD_F32  : out->f1 = p->u.f32; break;
	case XTK_EVENT_PAYLOAD_F64  : out->d1 = p->u.f64; break;
	case XTK_EVENT_PAYLOAD_STRING :
		out->str     = p->u.string.data;
		out->str_len = p->u.string.len;
		break;
	case XTK_EVENT_PAYLOAD_QUERY :
		out->str     = p->u.query.text;
		out->str_len = p->u.query.len;
		out->i1      = p->u.query.index;
		break;
	case XTK_EVENT_PAYLOAD_RATING :
		out->d1 = p->u.rating.value;
		out->i1 = p->u.rating.count;
		break;
	default : break;
	}
}

static void unpack_struct_payload(GxEvent *out, XtkEventPayload const *p) {
	switch (p->kind) {
	case XTK_EVENT_PAYLOAD_INDEX_BOOL :
		out->i1 = p->u.index_bool.index;
		out->b  = p->u.index_bool.value;
		break;
	case XTK_EVENT_PAYLOAD_RANGE :
		out->f1 = p->u.range.start;
		out->f2 = p->u.range.end;
		break;
	case XTK_EVENT_PAYLOAD_WINDOW :
		out->i1 = p->u.window.first;
		out->i2 = p->u.window.last;
		out->u1 = p->u.window.lanes;
		break;
	case XTK_EVENT_PAYLOAD_SCROLL :
		out->f1 = p->u.scroll.x;
		out->f2 = p->u.scroll.y;
		out->f3 = p->u.scroll.max_x;
		out->f4 = p->u.scroll.max_y;
		break;
	case XTK_EVENT_PAYLOAD_MOVE :
		out->i1 = p->u.move.from;
		out->i2 = p->u.move.to;
		break;
	case XTK_EVENT_PAYLOAD_KEY :
		out->u1 = p->u.key.code;
		out->u2 = p->u.key.mods;
		break;
	default : break;
	}
}

static uint32_t event_cb(void *arg, XtkEvent const *event) {
	GxEvent out = {
	  .id           = event->id,
	  .cause        = event->cause,
	  .change_src   = event->change.source,
	  .change_rev   = event->change.revision,
	  .payload_kind = event->payload.kind,
	};
	unpack_scalar_payload(&out, &event->payload);
	unpack_struct_payload(&out, &event->payload);
	return gxEventTrampoline(( uintptr_t ) arg, &out);
}

XtkSubRef gx_on(XtkTxn *txn, int kind, uint64_t target, uint32_t event, uintptr_t handle) {
	uint32_t phases = (event == XTK_EVENT_KEY_DOWN || event == XTK_EVENT_KEY_UP)
	                  ? (XTK_EVENT_PHASE_MASK_TARGET | XTK_EVENT_PHASE_MASK_BUBBLE)
	                  : XTK_EVENT_PHASE_MASK_TARGET;
	return xtk_txn_on(txn, ref(kind, target), event, phases, event_cb, ( void * ) handle);
}

bool gx_off(XtkTxn *txn, XtkSubId sub) { return xtk_txn_off(txn, sub); }

bool gx_setitems(XtkTxn *txn, int kind, uint64_t target, char const *blob, int32_t const *offs, int count) {
	if (count <= 0) return xtk_txn_setitems(txn, ref(kind, target), NULL, 0);
	char const **ptrs = calloc(( size_t ) count, sizeof(*ptrs));
	if (!ptrs) return false;
	for (int i = 0; i < count; i++) ptrs [i] = blob_str(blob, offs [i]);
	bool ok = xtk_txn_setitems(txn, ref(kind, target), ptrs, count);
	free(ptrs);
	return ok;
}

bool gx_settabs(
  XtkTxn *txn, int kind, uint64_t target, char const *blob, int32_t const *icon_offs, int32_t const *label_offs,
  int count
) {
	if (count <= 0) return xtk_txn_settabs(txn, ref(kind, target), NULL, 0);
	XtkTabDesc *tabs = calloc(( size_t ) count, sizeof(*tabs));
	if (!tabs) return false;
	for (int i = 0; i < count; i++)
		tabs [i] = (XtkTabDesc) {.icon = blob_str(blob, icon_offs [i]), .label = blob_str(blob, label_offs [i])};
	bool ok = xtk_txn_settabs(txn, ref(kind, target), tabs, count);
	free(tabs);
	return ok;
}

bool gx_setselitems(
  XtkTxn *txn, int kind, uint64_t target, char const *blob, int32_t const *text_offs, int32_t const *icon_offs,
  uint8_t const *disabled, int count
) {
	if (count <= 0) return xtk_txn_setselitems(txn, ref(kind, target), NULL, 0);
	XtkSelectorItem *items = calloc(( size_t ) count, sizeof(*items));
	if (!items) return false;
	for (int i = 0; i < count; i++) {
		items [i] = (XtkSelectorItem) {
		  .text     = blob_str(blob, text_offs [i]),
		  .icon     = blob_str(blob, icon_offs [i]),
		  .disabled = disabled [i] != 0,
		};
	}
	bool ok = xtk_txn_setselitems(txn, ref(kind, target), items, count);
	free(items);
	return ok;
}

bool gx_setnav(
  XtkTxn *txn, int kind, uint64_t target, uint32_t const *kinds, char const *blob, int32_t const *icon_offs,
  int32_t const *label_offs, int count, int titlebar, int32_t title_off
) {
	XtkNavItemDesc *items = count > 0 ? calloc(( size_t ) count, sizeof(*items)) : NULL;
	if (count > 0 && !items) return false;
	for (int i = 0; i < count; i++) {
		items [i] = (XtkNavItemDesc) {
		  .kind  = ( XtkNavKind ) kinds [i],
		  .icon  = blob_str(blob, icon_offs [i]),
		  .label = blob_str(blob, label_offs [i]),
		};
	}
	XtkNavDesc desc = {
	  .items            = items,
	  .nitem            = count,
	  .window_title_bar = ( uint8_t ) titlebar,
	  .app_title        = blob_str(blob, title_off),
	};
	bool ok = xtk_txn_setnav(txn, ref(kind, target), &desc);
	free(items);
	return ok;
}

static bool tree_fill_flat(
  int count, char const *blob, int32_t const *text_offs, int32_t const *icon_offs, uint8_t const *flags,
  int32_t const *depths, XtkTreeNodeDesc *desc, int *parent
) {
	int *stack = calloc(( size_t ) count, sizeof(*stack));
	if (!stack) return false;
	for (int i = 0; i < count; i++) {
		int depth     = depths [i];
		parent [i]    = depth > 0 ? stack [depth - 1] : -1;
		stack [depth] = i;
		desc [i]      = (XtkTreeNodeDesc) {
		  .text     = blob_str(blob, text_offs [i]),
		  .icon     = blob_str(blob, icon_offs [i]),
		  .expanded = (flags [i] & 1u) != 0,
		  .disabled = (flags [i] & 2u) != 0,
		  .checked  = (flags [i] & 4u) != 0,
		};
	}
	free(stack);
	return true;
}

static XtkTreeNodeDesc *tree_build_kids(int owner, int count, XtkTreeNodeDesc *desc, int const *parent, int *out_n) {
	int nkids = 0;
	for (int j = owner + 1; j < count; j++) nkids += parent [j] == owner;
	*out_n = nkids;
	if (!nkids) return NULL;
	XtkTreeNodeDesc *kids = calloc(( size_t ) nkids, sizeof(*kids));
	if (!kids) return NULL;
	int at = 0;
	for (int j = owner + 1; j < count; j++)
		if (parent [j] == owner) kids [at++] = desc [j];
	return kids;
}

bool gx_settree(
  XtkTxn *txn, int kind, uint64_t target, int count, char const *blob, int32_t const *text_offs,
  int32_t const *icon_offs, uint8_t const *flags, int32_t const *depths
) {
	if (count <= 0) {
		XtkTreeDesc empty = {0};
		return xtk_txn_settree(txn, ref(kind, target), &empty);
	}
	size_t           n      = ( size_t ) count;
	XtkTreeNodeDesc *desc   = calloc(n, sizeof(*desc));
	int             *parent = calloc(n, sizeof(*parent));
	void           **owned  = calloc(n + 1u, sizeof(*owned));
	if (!desc || !parent || !owned || !tree_fill_flat(count, blob, text_offs, icon_offs, flags, depths, desc, parent)) {
		free(desc);
		free(parent);
		free(owned);
		return false;
	}
	int              nowned = 0;
	XtkTreeNodeDesc *roots  = NULL;
	int              nroot  = 0;
	for (int i = count - 1; i >= -1; i--) {
		int              nkids = 0;
		XtkTreeNodeDesc *kids  = tree_build_kids(i, count, desc, parent, &nkids);
		if (kids) owned [nowned++] = kids;
		if (i >= 0) {
			desc [i].children    = kids;
			desc [i].child_count = nkids;
		}
		else {
			roots = kids;
			nroot = nkids;
		}
	}
	XtkTreeDesc tree = {.roots = roots, .nroot = nroot};
	bool        ok   = xtk_txn_settree(txn, ref(kind, target), &tree);
	for (int k = 0; k < nowned; k++) free(owned [k]);
	free(desc);
	free(parent);
	free(owned);
	return ok;
}

uint64_t gx_image_respath(char const *path) { return flux_image_respath(path); }

bool     gx_animations_enabled(void) { return flux_animations_enabled(); }

void     gx_set_animations(int mode) { flux_set_animations_override(mode); }

bool     gx_system_dark(void) { return flux_theme_systemdark(); }

bool     gx_set_backdrop(FluxApp *app, int backdrop) {
	if (!app) return false;
	flux_window_setbackdrop(flux_app_window(app), backdrop);
	return true;
}

int gx_nav_transition(int prev, int next, int mode) {
	return ( int ) xtk_nav_recommended_transition(prev, next, ( XtkNavPaneMode ) mode);
}

uint32_t gx_catalog_mirrors(uint32_t type, uint32_t event, uint32_t *out) {
	return xtk_catalog_mirrors(( XtkCtrlType ) type, ( XtkEventId ) event, out);
}

bool        gx_catalog_tabstop(uint32_t type) { return xtk_catalog_tabstop(( XtkCtrlId ) type); }

XtkChannel *gx_channel_create(XtkScene *s) { return s ? xtk_channel_create(*s) : NULL; }

void        gx_channel_destroy(XtkChannel *ch) {
	if (ch) xtk_channel_destroy(ch);
}

uint32_t gx_channel_pending(XtkChannel const *ch) { return ch ? xtk_channel_pending(ch) : 0u; }

void     gx_channel_clear(XtkChannel *ch) {
	if (ch) xtk_channel_clear(ch);
}

bool gx_channel_set(
  XtkChannel *ch, uint64_t target, uint32_t id, int kind, int64_t iv, double dv, char const *ptr, uint32_t len
) {
	return xtk_channel_set(ch, target, id, mk_val(kind, iv, dv, ptr, len), (XtkChangeStamp) {0});
}

bool gx_channel_commit(XtkChannel *ch, int32_t *diag3) {
	XtkBatchDiag d  = {0};
	bool         ok = xtk_channel_commit(ch, &d);
	if (diag3) {
		diag3 [0] = ( int32_t ) d.stage;
		diag3 [1] = ( int32_t ) d.error;
		diag3 [2] = ( int32_t ) d.failed_op;
	}
	return ok;
}

void gx_buf_replace(void **dst, size_t *dst_len, void const *src, size_t src_len) {
	free(*dst);
	*dst     = NULL;
	*dst_len = 0;
	if (!src || !src_len) return;
	void *copy = malloc(src_len);
	if (!copy) return;
	memcpy(copy, src, src_len);
	*dst     = copy;
	*dst_len = src_len;
}

void gx_buf_free(void **dst, size_t *dst_len) {
	free(*dst);
	*dst     = NULL;
	*dst_len = 0;
}

#ifdef XENT_GO_HOT
extern void gxGoHotDrain(void);
extern void gxGoHotExport(GxHotHost *h);
extern bool gxGoHotPreflight(void const *model_data, size_t model_len);
extern void gxGoHotAttach(GxHotHost *h, bool keep);
extern void gxGoHotDetach(GxHotHost *h, bool keep);
extern void gxGoHotFrame(void);

GxHotMod   *gx_hot_mod_table(void) {
	static GxHotMod mod = {
	  .abi          = 1u,
	  .runtime_hash = 0x58454e54474f3032ull,
	  .drain        = gxGoHotDrain,
	  .export_model = gxGoHotExport,
	  .preflight    = gxGoHotPreflight,
	  .attach       = gxGoHotAttach,
	  .detach       = gxGoHotDetach,
	  .frame        = gxGoHotFrame,
	};
	return &mod;
}

typedef struct GxHotRunner {
	GxHotHost host;
	GxHotMod *cur;
} GxHotRunner;

static GxHotMod *hot_entry(void *lib) {
	void *sym = flux_hot_symbol(lib, "xent_go_hot_entry");
	if (!sym) return NULL;
	GxHotMod *(*fn)(void) = NULL;
	memcpy(&fn, &sym, sizeof(fn));
	return fn();
}

static FluxHotEvent hot_swap(void *ctx, void *prev, void *next) {
	GxHotRunner *r  = ( GxHotRunner * ) ctx;
	GxHotMod    *nd = hot_entry(next);
	if (!nd) return FLUX_HOT_LOAD_FAILED;
	if (nd->abi != 1u) return FLUX_HOT_ABI_CHANGED;
	if (!prev || !r->cur) {
		nd->attach(&r->host, false);
		r->cur = nd;
		return FLUX_HOT_RELOADED;
	}
	GxHotMod *od = r->cur;
	od->drain();
	od->export_model(&r->host);
	if (!nd->preflight(r->host.model_data, r->host.model_len)) return FLUX_HOT_FRAME_FAILED;
	bool keep = od->runtime_hash == nd->runtime_hash;
	od->detach(&r->host, keep);
	nd->attach(&r->host, keep);
	r->cur = nd;
	if (!keep) flux_hot_print("[hot] xent-go runtime changed; rebuilt UI, control state reset\n");
	return FLUX_HOT_RELOADED;
}

static void hot_frame(void *ctx) {
	GxHotRunner *r = ( GxHotRunner * ) ctx;
	if (r->cur) r->cur->frame();
}

int gx_hot_run(
  uint16_t const *title, int width, int height, int theme, int backdrop, uint16_t const *module, uint16_t const *build,
  uint16_t const *watch, uint16_t const *build_dir
) {
	FluxApp *flux = gx_app_create(title, width, height, theme, backdrop);
	if (!flux) return 1;
	XtkHost *xhost = flux_app_attachhost(flux);
	if (!xhost) {
		flux_app_destroy(flux);
		return 1;
	}
	GxHotRunner runner = {
	  .host = {.flux = flux, .host = xhost}
    };
	FluxHotCfg cfg = {
	  .module    = ( wchar_t const * ) module,
	  .build     = ( wchar_t const * ) build,
	  .watch     = ( wchar_t const * ) watch,
	  .build_dir = ( wchar_t const * ) build_dir,
	};
	FluxHotHooks   hooks  = {.swap = hot_swap, .ctx = &runner};
	FluxHotLoader *loader = flux_hot_loader_open(flux, &cfg, &hooks);
	if (!loader) {
		gx_app_destroy_all(flux, xhost);
		return 1;
	}
	runner.host.running = true;
	flux_app_onframe(flux, hot_frame, &runner);
	flux_app_redraw(flux);
	int code = flux_app_run(flux);
	flux_app_onframe(flux, NULL, NULL);
	flux_hot_loader_stop(loader);
	if (runner.cur) runner.cur->detach(&runner.host, false);
	gx_buf_free(&runner.host.model_data, &runner.host.model_len);
	gx_buf_free(&runner.host.tree_data, &runner.host.tree_len);
	flux_hot_loader_close(loader);
	gx_app_destroy_all(flux, xhost);
	return code;
}

void gx_hot_print(char const *text) { flux_hot_print(text); }
#endif
