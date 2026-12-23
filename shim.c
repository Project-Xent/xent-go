// clang-format off
//go:build dev || hot
// clang-format on

#include "shim.h"

#include <stdlib.h>
#include <string.h>

static_assert(sizeof(GxEvent) == 104, "GxEvent size mismatch with Go");
static_assert(offsetof(GxEvent, change_src) == 8, "GxEvent.change_src");
static_assert(offsetof(GxEvent, b) == 28, "GxEvent.b");
static_assert(offsetof(GxEvent, i1) == 32, "GxEvent.i1");
static_assert(offsetof(GxEvent, d1) == 56, "GxEvent.d1");
static_assert(offsetof(GxEvent, str) == 72, "GxEvent.str");
static_assert(offsetof(GxEvent, ranges) == 88, "GxEvent.ranges");

static_assert(sizeof(GxCall) == 216, "GxCall size mismatch with Go");
static_assert(offsetof(GxCall, u32) == 4, "GxCall.u32");
static_assert(offsetof(GxCall, i64) == 24, "GxCall.i64");
static_assert(offsetof(GxCall, f64) == 56, "GxCall.f64");
static_assert(offsetof(GxCall, f32) == 88, "GxCall.f32");
static_assert(offsetof(GxCall, ptr) == 136, "GxCall.ptr");
static_assert(offsetof(GxCall, ret) == 200, "GxCall.ret");

static_assert(XTK_REF_NONE == 0 && XTK_REF_EXISTING == 1 && XTK_REF_LOCAL == 2, "XtkNodeRefKind");
static_assert(XTK_VALUE_NONE == 0 && XTK_VALUE_BOOL == 1 && XTK_VALUE_I32 == 2, "XtkValueKind");
static_assert(XTK_VALUE_F32 == 3 && XTK_VALUE_F64 == 4 && XTK_VALUE_ENUM == 5, "XtkValueKind");
static_assert(XTK_VALUE_COLOR == 6 && XTK_VALUE_STRING == 7 && XTK_VALUE_RESOURCE == 8, "XtkValueKind");
static_assert(XTK_VALUE_BYTES == 9, "XtkValueKind");
static_assert(XTK_EVENT_REALIZE == 19, "XTK_EVENT_REALIZE");
static_assert(XTK_EVENT_CONTINUE == 0 && XTK_EVENT_HANDLED == 1, "XtkEventDisposition");
static_assert(XTK_EVENT_PREVENT_DEFAULT == 2 && XTK_EVENT_STOP_PROPAGATION == 4, "XtkEventDisposition");
static_assert(XTK_EVENT_CAUSE_USER == 1, "XTK_EVENT_CAUSE_USER");
static_assert(XTK_KEY_MOD_NONE == 0 && XTK_KEY_MOD_SHIFT == 1 && XTK_KEY_MOD_CTRL == 2, "XtkKeyMod");
static_assert(XTK_KEY_MOD_ALT == 4 && XTK_KEY_MOD_META == 8 && XTK_KEY_MOD_REPEAT == 16, "XtkKeyMod");
static_assert(FLUX_BACKDROP_NONE == 0 && FLUX_BACKDROP_MICA == 1, "FluxBackdropType");
static_assert(FLUX_BACKDROP_MICA_ALT == 2 && FLUX_BACKDROP_ACRYLIC == 3, "FluxBackdropType");
static_assert(XTK_MIRROR_MAX == 2u && XTK_LOCAL_INVALID == 0xffffffffu, "XTK limits");
static_assert(XTK_PROP_GROUPS == 160, "XTK_PROP_GROUPS");
static_assert(XTK_PROP_STYLE_BG == 204 && XTK_PROP_CONNECTED_COORD == 218, "XTK_PROP_STYLE/MOTION/CONNECTED");

typedef uintptr_t (*GxFrameCb)(uintptr_t rt_handle);
typedef uintptr_t (*GxEventCb)(uintptr_t handle, GxEvent *ev);

static GxFrameCb  g_frame_cb;
static GxEventCb  g_event_cb;

static XtkNodeRef ref(int kind, uint64_t value) {
	if (kind == XTK_REF_EXISTING) return xtk_ref_existing(( XtkCtrl ) value);
	if (kind == XTK_REF_LOCAL) return xtk_ref_local(( XtkLocalId ) value);
	return xtk_ref_none();
}

static XtkValue scalar_val(int kind, int64_t iv, double dv) {
	XtkValue v = {.kind = ( XtkValueKind ) kind};
	if (kind == XTK_VALUE_BOOL) v.u.b = iv != 0;
	else if (kind == XTK_VALUE_I32) v.u.i32 = ( int32_t ) iv;
	else if (kind == XTK_VALUE_F32) v.u.f32 = ( float ) dv;
	else if (kind == XTK_VALUE_F64) v.u.f64 = dv;
	else if (kind == XTK_VALUE_ENUM) v.u.u32 = ( uint32_t ) iv;
	else if (kind == XTK_VALUE_COLOR) v.u.color.rgba = ( uint32_t ) iv;
	else if (kind == XTK_VALUE_RESOURCE) v.u.resource = ( XtkResource ) iv;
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

static void        frame_cb(void *ctx) {
	if (g_frame_cb) g_frame_cb(( uintptr_t ) ctx);
}

static void redraw_cb(void *ctx) { flux_app_redraw(( FluxApp * ) ctx); }

static void close_cb(void *ctx) { PostMessageW(flux_app_hwnd(( FluxApp * ) ctx), WM_CLOSE, 0, 0); }

static void unpack_scalar_payload(GxEvent *out, XtkEventPayload const *p) {
	if (p->kind == XTK_EVENT_PAYLOAD_BOOL) out->b = p->u.b ? 1u : 0u;
	else if (p->kind == XTK_EVENT_PAYLOAD_I32) out->i1 = p->u.i32;
	else if (p->kind == XTK_EVENT_PAYLOAD_F32) out->f1 = p->u.f32;
	else if (p->kind == XTK_EVENT_PAYLOAD_F64) out->d1 = p->u.f64;
	else if (p->kind == XTK_EVENT_PAYLOAD_STRING) {
		out->str     = ( uintptr_t ) p->u.string.data;
		out->str_len = p->u.string.len;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_QUERY) {
		out->str     = ( uintptr_t ) p->u.query.text;
		out->str_len = p->u.query.len;
		out->i1      = p->u.query.index;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_RATING) {
		out->d1 = p->u.rating.value;
		out->i1 = p->u.rating.count;
	}
}

static void unpack_struct_payload_a(GxEvent *out, XtkEventPayload const *p) {
	if (p->kind == XTK_EVENT_PAYLOAD_INDEX_BOOL) {
		out->i1 = p->u.index_bool.index;
		out->b  = p->u.index_bool.value ? 1u : 0u;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_RANGE) {
		out->f1 = p->u.range.start;
		out->f2 = p->u.range.end;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_RANGES) {
		out->ranges       = ( uintptr_t ) p->u.ranges.data;
		out->ranges_count = p->u.ranges.count;
		out->i1           = p->u.ranges.lead;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_WINDOW) {
		out->i1 = p->u.window.first;
		out->i2 = p->u.window.last;
		out->u1 = ( uint32_t ) p->u.window.lanes;
	}
}

static void unpack_struct_payload_b(GxEvent *out, XtkEventPayload const *p) {
	if (p->kind == XTK_EVENT_PAYLOAD_SCROLL) {
		out->f1 = p->u.scroll.x;
		out->f2 = p->u.scroll.y;
		out->f3 = p->u.scroll.max_x;
		out->f4 = p->u.scroll.max_y;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_MOVE) {
		out->i1 = p->u.move.from;
		out->i2 = p->u.move.to;
	}
	else if (p->kind == XTK_EVENT_PAYLOAD_KEY) {
		out->u1 = p->u.key.code;
		out->u2 = p->u.key.mods;
	}
}

static uint32_t event_cb(void *arg, XtkEvent const *event) {
	if (!g_event_cb) return XTK_EVENT_CONTINUE;
	GxEvent out = {
	  .id           = event->id,
	  .cause        = event->cause,
	  .change_src   = event->change.source,
	  .change_rev   = event->change.revision,
	  .payload_kind = event->payload.kind,
	};
	unpack_scalar_payload(&out, &event->payload);
	unpack_struct_payload_a(&out, &event->payload);
	unpack_struct_payload_b(&out, &event->payload);
	return ( uint32_t ) g_event_cb(( uintptr_t ) arg, &out);
}

static void op_set_callbacks(GxCall *c) {
	g_frame_cb = ( GxFrameCb ) c->ptr [0];
	g_event_cb = ( GxEventCb ) c->ptr [1];
}

static void op_use_ctrl(GxCall *c) {
	if (c->u32 [0] == XTK_CTRL_GROUPHEADER) flux_controls_use(&flux_ctrl_groupheader);
	else if (c->u32 [0] == XTK_CTRL_LISTITEM) flux_controls_use(&flux_ctrl_listitem);
	else if (c->u32 [0] == XTK_CTRL_TREEITEM) flux_controls_use(&flux_ctrl_treeitem);
}

static void op_app_create(GxCall *c) {
	flux_controls_all();
	FluxAppCfg cfg = {
	  .title    = ( wchar_t const * ) c->ptr [0],
	  .width    = ( int ) c->i64 [0],
	  .height   = ( int ) c->i64 [1],
	  .theme    = ( FluxThemeMode ) c->i64 [2],
	  .backdrop = ( FluxBackdropType ) c->i64 [3],
	};
	c->ret [0] = ( uintptr_t ) flux_app_create(&cfg);
}

static void op_app_attach_host(GxCall *c) { c->ret [0] = ( uintptr_t ) flux_app_attachhost(( FluxApp * ) c->ptr [0]); }

static void op_app_destroy_all(GxCall *c) {
	FluxApp *app  = ( FluxApp * ) c->ptr [0];
	XtkHost *host = ( XtkHost * ) c->ptr [1];
	if (host) flux_host_destroy(host);
	if (app) flux_app_destroy(app);
}

static void op_app_set_focus(GxCall *c) { flux_app_setfocus(( FluxApp * ) c->ptr [0], ( XtkCtrl ) c->i64 [0]); }

static void op_app_run_loop(GxCall *c) {
	FluxApp *app = ( FluxApp * ) c->ptr [0];
	flux_app_onframe(app, frame_cb, ( void * ) c->ptr [1]);
	flux_app_redraw(app);
	int code = flux_app_run(app);
	flux_app_onframe(app, NULL, NULL);
	c->ret [0] = ( uint64_t ) ( int64_t ) code;
}

static void op_app_redraw_now(GxCall *c) { flux_app_redraw(( FluxApp * ) c->ptr [0]); }

static void op_wake(GxCall *c) {
	FluxApp *app = ( FluxApp * ) c->ptr [0];
	c->ret [0]   = (app && flux_app_invoke(app, redraw_cb, app)) ? 1u : 0u;
}

static void op_app_close(GxCall *c) {
	FluxApp *app = ( FluxApp * ) c->ptr [0];
	c->ret [0]   = (app && flux_app_invoke(app, close_cb, app)) ? 1u : 0u;
}

static void op_scene_new(GxCall *c) {
	XtkHost  *host = ( XtkHost * ) c->ptr [0];
	XtkScene *s    = malloc(sizeof(*s));
	if (s) *s = xtk_scene_fromhost(host);
	c->ret [0] = ( uintptr_t ) s;
}

static void op_scene_free(GxCall *c) { free(( XtkScene * ) c->ptr [0]); }

static void op_scene_root(GxCall *c) { c->ret [0] = ( uint64_t ) xtk_scene_root(( XtkScene const * ) c->ptr [0]); }

static void op_txn_begin(GxCall *c) {
	XtkTxn *txn = malloc(sizeof(*txn));
	if (txn && xtk_txn_begin(( XtkScene * ) c->ptr [0], txn)) {
		c->ret [0] = ( uintptr_t ) txn;
		return;
	}
	free(txn);
	c->ret [0] = 0u;
}

static void op_txn_commit(GxCall *c) {
	XtkTxn         *txn    = ( XtkTxn * ) c->ptr [0];
	XtkBatchDiag    d      = {0};
	XtkBatchResult *result = xtk_txn_commit(txn, &d);
	c->u32 [0]             = ( uint32_t ) d.stage;
	c->u32 [1]             = ( uint32_t ) d.error;
	c->u32 [2]             = ( uint32_t ) d.failed_op;
	free(txn);
	c->ret [0] = ( uintptr_t ) result;
}

static void op_txn_abort(GxCall *c) {
	XtkTxn *txn = ( XtkTxn * ) c->ptr [0];
	xtk_txn_abort(txn);
	free(txn);
}

static void op_result_destroy(GxCall *c) { xtk_batchresult_destroy(( XtkBatchResult * ) c->ptr [0]); }

static void op_result_ctrl(GxCall *c) {
	XtkBatchResult const *r = ( XtkBatchResult const * ) c->ptr [0];
	c->ret [0]              = ( uint64_t ) r->controls [c->u32 [0]].control;
}

static void op_result_sub(GxCall *c) {
	XtkBatchResult const *r = ( XtkBatchResult const * ) c->ptr [0];
	c->ret [0]              = ( uint64_t ) r->subscriptions [c->u32 [0]].id;
}

static void op_create(GxCall *c) {
	XtkTxn         *txn   = ( XtkTxn * ) c->ptr [0];
	uint32_t const *ids   = ( uint32_t const * ) c->ptr [1];
	uint8_t const  *kinds = ( uint8_t const * ) c->ptr [2];
	int64_t const  *ivals = ( int64_t const * ) c->ptr [3];
	double const   *dvals = ( double const * ) c->ptr [4];
	char const     *blob  = ( char const * ) c->ptr [5];
	uint32_t const *offs  = ( uint32_t const * ) c->ptr [6];
	uint32_t const *lens  = ( uint32_t const * ) c->ptr [7];
	uint32_t        count = c->u32 [3];
	XtkPropPatch    stack [32];
	XtkPropPatch   *patches = count <= 32u ? stack : calloc(count, sizeof(*patches));
	if (!patches) {
		c->ret [0] = XTK_LOCAL_INVALID;
		return;
	}
	for (uint32_t i = 0; i < count; i++) {
		char const *ptr = blob ? blob + offs [i] : NULL;
		patches [i] = (XtkPropPatch) {.id = ids [i], .value = mk_val(kinds [i], ivals [i], dvals [i], ptr, lens [i])};
	}
	XtkNodeRef pk = ref(( int ) c->u32 [1], ( uint64_t ) c->i64 [0]);
	XtkNodeRef bk = ref(( int ) c->u32 [2], ( uint64_t ) c->i64 [1]);
	c->ret [0]    = ( uint64_t ) xtk_txn_create(txn, c->u32 [0], pk, bk, patches, count);
	if (patches != stack) free(patches);
}

static void op_set(GxCall *c) {
	XtkValue       v     = mk_val(( int ) c->u32 [1], c->i64 [1], c->f64 [0], ( char const * ) c->ptr [1], c->u32 [2]);
	XtkChangeStamp stamp = {.source = ( uint64_t ) c->i64 [2], .revision = ( uint64_t ) c->i64 [3]};
	c->ret [0] = xtk_txn_set(( XtkTxn * ) c->ptr [0], xtk_ref_existing(( uint64_t ) c->i64 [0]), c->u32 [0], v, stamp);
}

static void op_drop(GxCall *c) {
	c->ret [0] = xtk_txn_drop(( XtkTxn * ) c->ptr [0], xtk_ref_existing(( uint64_t ) c->i64 [0]));
}

static void op_move(GxCall *c) {
	XtkNodeRef ck = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [1]);
	XtkNodeRef bk = ref(( int ) c->u32 [1], ( uint64_t ) c->i64 [2]);
	c->ret [0]    = xtk_txn_move(( XtkTxn * ) c->ptr [0], xtk_ref_existing(( uint64_t ) c->i64 [0]), ck, bk);
}

static void op_on(GxCall *c) {
	uint32_t   ev     = c->u32 [1];
	uint32_t   phases = (ev == XTK_EVENT_KEY_DOWN || ev == XTK_EVENT_KEY_UP)
	                    ? (XTK_EVENT_PHASE_MASK_TARGET | XTK_EVENT_PHASE_MASK_BUBBLE)
	                    : XTK_EVENT_PHASE_MASK_TARGET;
	XtkNodeRef tg     = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	c->ret [0] = ( uint64_t ) xtk_txn_on(( XtkTxn * ) c->ptr [0], tg, ev, phases, event_cb, ( void * ) c->ptr [1]);
}

static void op_off(GxCall *c) { c->ret [0] = xtk_txn_off(( XtkTxn * ) c->ptr [0], ( XtkSubId ) c->i64 [0]); }

static void op_set_items(GxCall *c) {
	XtkTxn        *txn   = ( XtkTxn * ) c->ptr [0];
	XtkNodeRef     tg    = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	int            count = ( int ) c->u32 [1];
	char const    *blob  = ( char const * ) c->ptr [1];
	int32_t const *offs  = ( int32_t const * ) c->ptr [2];
	if (count <= 0) {
		c->ret [0] = xtk_txn_setitems(txn, tg, NULL, 0);
		return;
	}
	char const **ptrs = calloc(( size_t ) count, sizeof(*ptrs));
	if (!ptrs) {
		c->ret [0] = 0u;
		return;
	}
	for (int i = 0; i < count; i++) ptrs [i] = blob_str(blob, offs [i]);
	c->ret [0] = xtk_txn_setitems(txn, tg, ptrs, count);
	free(ptrs);
}

static void op_set_tabs(GxCall *c) {
	XtkTxn        *txn   = ( XtkTxn * ) c->ptr [0];
	XtkNodeRef     tg    = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	int            count = ( int ) c->u32 [1];
	char const    *blob  = ( char const * ) c->ptr [1];
	int32_t const *ioffs = ( int32_t const * ) c->ptr [2];
	int32_t const *loffs = ( int32_t const * ) c->ptr [3];
	uint8_t const *fixed = ( uint8_t const * ) c->ptr [4];
	if (count <= 0) {
		c->ret [0] = xtk_txn_settabs(txn, tg, NULL, 0);
		return;
	}
	XtkTabDesc *tabs = calloc(( size_t ) count, sizeof(*tabs));
	if (!tabs) {
		c->ret [0] = 0u;
		return;
	}
	for (int i = 0; i < count; i++)
		tabs [i] = (XtkTabDesc) {
		  .icon = blob_str(blob, ioffs [i]), .label = blob_str(blob, loffs [i]), .not_closable = fixed [i] != 0};
	c->ret [0] = xtk_txn_settabs(txn, tg, tabs, count);
	free(tabs);
}

static void op_set_sel_items(GxCall *c) {
	XtkTxn        *txn   = ( XtkTxn * ) c->ptr [0];
	XtkNodeRef     tg    = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	int            count = ( int ) c->u32 [1];
	char const    *blob  = ( char const * ) c->ptr [1];
	int32_t const *toffs = ( int32_t const * ) c->ptr [2];
	int32_t const *ioffs = ( int32_t const * ) c->ptr [3];
	uint8_t const *dis   = ( uint8_t const * ) c->ptr [4];
	if (count <= 0) {
		c->ret [0] = xtk_txn_setselitems(txn, tg, NULL, 0);
		return;
	}
	XtkSelectorItem *items = calloc(( size_t ) count, sizeof(*items));
	if (!items) {
		c->ret [0] = 0u;
		return;
	}
	for (int i = 0; i < count; i++) {
		items [i] = (XtkSelectorItem) {
		  .text     = blob_str(blob, toffs [i]),
		  .icon     = blob_str(blob, ioffs [i]),
		  .disabled = dis [i] != 0,
		};
	}
	c->ret [0] = xtk_txn_setselitems(txn, tg, items, count);
	free(items);
}

static void op_set_seg_items(GxCall *c) {
	XtkTxn        *txn   = ( XtkTxn * ) c->ptr [0];
	XtkNodeRef     tg    = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	int            count = ( int ) c->u32 [1];
	char const    *blob  = ( char const * ) c->ptr [1];
	int32_t const *toffs = ( int32_t const * ) c->ptr [2];
	int32_t const *ioffs = ( int32_t const * ) c->ptr [3];
	int32_t const *hoffs = ( int32_t const * ) c->ptr [4];
	uint8_t const *dis   = ( uint8_t const * ) c->ptr [5];
	if (count <= 0) {
		c->ret [0] = xtk_txn_setsegitems(txn, tg, NULL, 0);
		return;
	}
	XtkSegmentedItem *items = calloc(( size_t ) count, sizeof(*items));
	if (!items) {
		c->ret [0] = 0u;
		return;
	}
	for (int i = 0; i < count; i++) {
		items [i] = (XtkSegmentedItem) {
		  .text     = blob_str(blob, toffs [i]),
		  .icon     = blob_str(blob, ioffs [i]),
		  .tip      = blob_str(blob, hoffs [i]),
		  .disabled = dis [i] != 0,
		};
	}
	c->ret [0] = xtk_txn_setsegitems(txn, tg, items, count);
	free(items);
}

static void op_set_nav(GxCall *c) {
	XtkTxn         *txn   = ( XtkTxn * ) c->ptr [0];
	XtkNodeRef      tg    = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	uint32_t const *kinds = ( uint32_t const * ) c->ptr [1];
	char const     *blob  = ( char const * ) c->ptr [2];
	int32_t const  *ioffs = ( int32_t const * ) c->ptr [3];
	int32_t const  *loffs = ( int32_t const * ) c->ptr [4];
	uint8_t const  *flags = ( uint8_t const * ) c->ptr [5];
	int32_t const  *badge = ( int32_t const * ) c->ptr [6];
	int             count = ( int ) c->u32 [1];
	XtkNavItemDesc *items = count > 0 ? calloc(( size_t ) count, sizeof(*items)) : NULL;
	if (count > 0 && !items) {
		c->ret [0] = 0u;
		return;
	}
	for (int i = 0; i < count; i++) {
		items [i] = (XtkNavItemDesc) {
		  .kind        = ( XtkNavKind ) kinds [i],
		  .icon        = blob_str(blob, ioffs [i]),
		  .label       = blob_str(blob, loffs [i]),
		  .unrealized  = (flags [i] & 1u) != 0,
		  .expanded    = (flags [i] & 2u) != 0,
		  .has_badge   = (flags [i] & 4u) != 0,
		  .badge_mode  = ( XtkBadgeMode ) badge [i * 3],
		  .badge_value = badge [i * 3 + 1],
		  .badge_icon  = blob_str(blob, badge [i * 3 + 2]),
		};
	}
	XtkNavDesc desc = {
	  .items            = items,
	  .nitem            = count,
	  .window_title_bar = ( uint8_t ) c->u32 [2],
	  .app_title        = blob_str(blob, ( int32_t ) c->u32 [3]),
	};
	c->ret [0] = xtk_txn_setnav(txn, tg, &desc);
	free(items);
}

static void op_set_tree(GxCall *c) {
	XtkTxn          *txn    = ( XtkTxn * ) c->ptr [0];
	XtkNodeRef       tg     = ref(( int ) c->u32 [0], ( uint64_t ) c->i64 [0]);
	size_t           n      = ( int ) c->u32 [1] > 0 ? c->u32 [1] : 0u;
	char const      *blob   = ( char const * ) c->ptr [1];
	int32_t const   *texts  = ( int32_t const * ) c->ptr [2];
	int32_t const   *icons  = ( int32_t const * ) c->ptr [3];
	uint8_t const   *flags  = ( uint8_t const * ) c->ptr [4];
	int32_t const   *depths = ( int32_t const * ) c->ptr [5];
	XtkTreeNodeDesc *nodes  = calloc(n + 1u, sizeof(*nodes));
	size_t          *owner  = calloc(n + 1u, sizeof(*owner));
	size_t          *stack  = calloc(n + 1u, sizeof(*stack));
	size_t          *first  = calloc(n + 2u, sizeof(*first));
	size_t          *used   = calloc(n + 1u, sizeof(*used));
	bool             ok     = nodes && owner && stack && first && used;
	for (size_t i = 0; ok && i < n; i++) {
		owner [i]          = depths [i] > 0 ? stack [depths [i] - 1] : 0u;
		stack [depths [i]] = i + 1u;
		first [owner [i] + 1u]++;
	}
	for (size_t i = 0; ok && i <= n; i++) first [i + 1u] += first [i];
	for (size_t i = 0; ok && i < n; i++)
		nodes [first [owner [i]] + used [owner [i]]++] = (XtkTreeNodeDesc) {
		  .text        = blob_str(blob, texts [i]),
		  .icon        = blob_str(blob, icons [i]),
		  .expanded    = (flags [i] & 1u) != 0,
		  .disabled    = (flags [i] & 2u) != 0,
		  .checked     = (flags [i] & 4u) != 0,
		  .unrealized  = (flags [i] & 8u) != 0,
		  .children    = &nodes [first [i + 1u]],
		  .child_count = ( int32_t ) (first [i + 2u] - first [i + 1u]),
		};
	if (ok) {
		XtkTreeDesc tree = {.roots = nodes, .nroot = ( int32_t ) first [1]};
		ok               = xtk_txn_settree(txn, tg, &tree);
	}
	c->ret [0] = ok;
	free(nodes);
	free(owner);
	free(stack);
	free(first);
	free(used);
}

static void op_image_respath(GxCall *c) { c->ret [0] = flux_image_respath(( char const * ) c->ptr [0]); }

static void op_image_respixels(GxCall *c) {
	c->ret [0] = flux_image_respixels(
	  ( void const * ) c->ptr [0], c->u32 [0], c->u32 [1], c->u32 [2], ( FluxPixelFormat ) c->i64 [0]
	);
}

static void op_image_resupdate(GxCall *c) {
	c->ret [0] = flux_image_resupdate(
				   ( XtkResource ) c->i64 [0], ( void const * ) c->ptr [0], c->u32 [0], c->u32 [1], c->u32 [2],
				   ( FluxPixelFormat ) c->i64 [1]
				 )
	             ? 1u
	             : 0u;
}

static void op_image_resfree(GxCall *c) { flux_image_resfree(( XtkResource ) c->i64 [0]); }

static void op_animations_enabled(GxCall *c) { c->ret [0] = flux_animations_enabled() ? 1u : 0u; }

static void op_set_animations(GxCall *c) { flux_anim_override(( int ) c->i64 [0]); }

static void op_system_dark(GxCall *c) { c->ret [0] = flux_theme_systemdark() ? 1u : 0u; }

static void op_set_backdrop(GxCall *c) {
	FluxApp *app = ( FluxApp * ) c->ptr [0];
	if (!app) {
		c->ret [0] = 0u;
		return;
	}
	flux_window_setbackdrop(flux_app_window(app), ( int ) c->i64 [0]);
	c->ret [0] = 1u;
}

static void op_nav_transition(GxCall *c) {
	c->ret [0] = ( uint64_t ) ( int64_t ) xtk_nav_transition(
	  ( int ) c->i64 [0], ( int ) c->i64 [1], ( XtkNavPaneMode ) c->i64 [2]
	);
}

static void op_catalog_mirrors(GxCall *c) {
	c->ret [0] = xtk_catalog_mirrors(( XtkCtrlType ) c->u32 [0], ( XtkEventId ) c->u32 [1], ( uint32_t * ) c->ptr [0]);
}

static void op_catalog_tabstop(GxCall *c) { c->ret [0] = xtk_catalog_tabstop(( XtkCtrlId ) c->u32 [0]) ? 1u : 0u; }

static void op_prop_default(GxCall *c) {
	XtkValue v = xtk_prop_default(( XtkCtrlId ) c->u32 [0], ( XtkPropertyId ) c->u32 [1], ( XtkValueKind ) c->u32 [2]);
	switch (v.kind) {
	case XTK_VALUE_BOOL : c->i64 [0] = v.u.b ? 1 : 0; break;
	case XTK_VALUE_I32  : c->i64 [0] = v.u.i32; break;
	case XTK_VALUE_ENUM : c->i64 [0] = v.u.u32; break;
	case XTK_VALUE_F32  : c->f64 [0] = v.u.f32; break;
	case XTK_VALUE_F64  : c->f64 [0] = v.u.f64; break;
	case XTK_VALUE_STRING :
		c->ret [0] = ( uintptr_t ) v.u.string.data;
		c->ret [1] = v.u.string.len;
		break;
	default : break;
	}
}

static void op_channel_create(GxCall *c) {
	XtkScene *s = ( XtkScene * ) c->ptr [0];
	c->ret [0]  = s ? ( uintptr_t ) xtk_channel_create(*s) : 0u;
}

static void op_channel_destroy(GxCall *c) {
	XtkChannel *ch = ( XtkChannel * ) c->ptr [0];
	if (ch) xtk_channel_destroy(ch);
}

static void op_channel_pending(GxCall *c) {
	XtkChannel const *ch = ( XtkChannel const * ) c->ptr [0];
	c->ret [0]           = ch ? xtk_channel_pending(ch) : 0u;
}

static void op_channel_clear(GxCall *c) {
	XtkChannel *ch = ( XtkChannel * ) c->ptr [0];
	if (ch) xtk_channel_clear(ch);
}

static void op_channel_set(GxCall *c) {
	XtkValue v = mk_val(( int ) c->u32 [1], c->i64 [1], c->f64 [0], ( char const * ) c->ptr [1], c->u32 [2]);
	c->ret [0]
	  = xtk_channel_set(( XtkChannel * ) c->ptr [0], ( uint64_t ) c->i64 [0], c->u32 [0], v, (XtkChangeStamp) {0});
}

static void op_channel_commit(GxCall *c) {
	XtkBatchDiag d  = {0};
	bool         ok = xtk_channel_commit(( XtkChannel * ) c->ptr [0], &d);
	c->u32 [0]      = ( uint32_t ) d.stage;
	c->u32 [1]      = ( uint32_t ) d.error;
	c->u32 [2]      = ( uint32_t ) d.failed_op;
	c->ret [0]      = ok ? 1u : 0u;
}

static XentColor dl_col(uint32_t rgba) {
	return xent_color_rgba(
	  ( uint8_t ) ((rgba >> 24) & 0xffu), ( uint8_t ) ((rgba >> 16) & 0xffu), ( uint8_t ) ((rgba >> 8) & 0xffu),
	  ( uint8_t ) (rgba & 0xffu)
	);
}

static XentRect dl_rect(GxCall const *c) { return (XentRect) {c->f32 [0], c->f32 [1], c->f32 [2], c->f32 [3]}; }

static void     op_dl_begin(GxCall *c) { c->ret [0] = ( uintptr_t ) xent_dl_begin(); }

static void     op_dl_abort(GxCall *c) { xent_dl_abort(( XentDlBuilder * ) c->ptr [0]); }

static void     op_dl_fill_rect(GxCall *c) {
	xent_dl_fillrect(( XentDlBuilder * ) c->ptr [0], dl_rect(c), dl_col(c->u32 [0]));
}

static void op_dl_stroke_rect(GxCall *c) {
	xent_dl_strokerect(( XentDlBuilder * ) c->ptr [0], dl_rect(c), dl_col(c->u32 [0]), c->f32 [4]);
}

static void op_dl_fill_rrect(GxCall *c) {
	xent_dl_fillrrectxy(( XentDlBuilder * ) c->ptr [0], dl_rect(c), c->f32 [4], c->f32 [5], dl_col(c->u32 [0]));
}

static void op_dl_stroke_rrect(GxCall *c) {
	xent_dl_strokerrectxy(
	  ( XentDlBuilder * ) c->ptr [0], dl_rect(c), c->f32 [4], c->f32 [5], dl_col(c->u32 [0]), c->f32 [6]
	);
}

static void op_dl_fill_rect_grad(GxCall *c) {
	XentLinearGrad g = {
	  c->f32 [4],
	  c->f32 [5],
	  c->f32 [6],
	  c->f32 [7],
	  c->f32 [8],
	  c->f32 [9],
	  dl_col(c->u32 [0]),
	  dl_col(c->u32 [1]),
	};
	xent_dl_fillrectgrad(( XentDlBuilder * ) c->ptr [0], dl_rect(c), &g);
}

static void op_dl_fill_ellipse(GxCall *c) {
	xent_dl_fillellipse(( XentDlBuilder * ) c->ptr [0], dl_rect(c), dl_col(c->u32 [0]));
}

static void op_dl_stroke_ellipse(GxCall *c) {
	xent_dl_strokeellipse(
	  ( XentDlBuilder * ) c->ptr [0], dl_rect(c), dl_col(c->u32 [0]), c->f32 [4], ( XentStrokeCap ) c->i64 [0]
	);
}

static void op_dl_stroke_line(GxCall *c) {
	xent_dl_strokeline(
	  ( XentDlBuilder * ) c->ptr [0], c->f32 [0], c->f32 [1], c->f32 [2], c->f32 [3], dl_col(c->u32 [0]), c->f32 [4],
	  ( XentStrokeCap ) c->i64 [0]
	);
}

static void op_dl_path_begin(GxCall *c) { c->ret [0] = xent_dl_pathbegin(( XentDlBuilder * ) c->ptr [0]); }

static void op_dl_path_move(GxCall *c) { xent_dl_pathmove(( XentDlBuilder * ) c->ptr [0], c->f32 [0], c->f32 [1]); }

static void op_dl_path_line(GxCall *c) { xent_dl_pathline(( XentDlBuilder * ) c->ptr [0], c->f32 [0], c->f32 [1]); }

static void op_dl_path_quad(GxCall *c) {
	xent_dl_pathquad(( XentDlBuilder * ) c->ptr [0], c->f32 [0], c->f32 [1], c->f32 [2], c->f32 [3]);
}

static void op_dl_path_cubic(GxCall *c) {
	xent_dl_pathcubic(
	  ( XentDlBuilder * ) c->ptr [0], c->f32 [0], c->f32 [1], c->f32 [2], c->f32 [3], c->f32 [4], c->f32 [5]
	);
}

static void op_dl_path_arc(GxCall *c) {
	xent_dl_patharc(
	  ( XentDlBuilder * ) c->ptr [0], c->f32 [0], c->f32 [1], c->f32 [2], c->u32 [0] != 0, c->u32 [1] != 0, c->f32 [3],
	  c->f32 [4]
	);
}

static void op_dl_path_close(GxCall *c) { xent_dl_pathclose(( XentDlBuilder * ) c->ptr [0]); }

static void op_dl_fill_path(GxCall *c) {
	xent_dl_fillpath(( XentDlBuilder * ) c->ptr [0], c->u32 [0], ( XentFillRule ) c->i64 [0], dl_col(c->u32 [1]));
}

static void op_dl_fill_path_grad(GxCall *c) {
	XentLinearGrad g = {
	  c->f32 [0],
	  c->f32 [1],
	  c->f32 [2],
	  c->f32 [3],
	  c->f32 [4],
	  c->f32 [5],
	  dl_col(c->u32 [1]),
	  dl_col(c->u32 [2]),
	};
	xent_dl_fillpathgrad(( XentDlBuilder * ) c->ptr [0], c->u32 [0], ( XentFillRule ) c->i64 [0], &g);
}

static void op_dl_stroke_path(GxCall *c) {
	XentStrokeStyle st = {
	  c->f32 [0],
	  c->f32 [1],
	  c->f32 [2],
	  ( XentStrokeCap ) c->i64 [0],
	  ( XentStrokeCap ) c->i64 [1],
	  ( XentStrokeCap ) c->i64 [2],
	  ( XentStrokeJoin ) c->i64 [3],
	  ( float const * ) c->ptr [1],
	  c->u32 [1],
	};
	xent_dl_strokepath(( XentDlBuilder * ) c->ptr [0], c->u32 [0], &st, dl_col(c->u32 [2]));
}

static void op_dl_stroke_path_grad(GxCall *c) {
	XentStrokeStyle st = {
	  c->f32 [0],
	  c->f32 [1],
	  c->f32 [2],
	  ( XentStrokeCap ) c->i64 [0],
	  ( XentStrokeCap ) c->i64 [1],
	  ( XentStrokeCap ) c->i64 [2],
	  ( XentStrokeJoin ) c->i64 [3],
	  ( float const * ) c->ptr [1],
	  c->u32 [1],
	};
	XentLinearGrad g = {
	  c->f32 [3],
	  c->f32 [4],
	  c->f32 [5],
	  c->f32 [6],
	  c->f32 [7],
	  c->f32 [8],
	  dl_col(c->u32 [2]),
	  dl_col(c->u32 [3]),
	};
	xent_dl_strokepathgrad(( XentDlBuilder * ) c->ptr [0], c->u32 [0], &st, &g);
}

static void op_dl_push_clip(GxCall *c) { xent_dl_pushcliprect(( XentDlBuilder * ) c->ptr [0], dl_rect(c)); }

static void op_dl_pop_clip(GxCall *c) { xent_dl_popclip(( XentDlBuilder * ) c->ptr [0]); }

static void op_dl_push_opacity(GxCall *c) { xent_dl_pushopacity(( XentDlBuilder * ) c->ptr [0], c->f32 [0]); }

static void op_dl_pop_opacity(GxCall *c) { xent_dl_popopacity(( XentDlBuilder * ) c->ptr [0]); }

static void op_dl_finish(GxCall *c) {
	c->ret [0] = 0u;
	c->ret [1] = 0u;
	XentDl *dl = xent_dl_end(( XentDlBuilder * ) c->ptr [0]);
	if (!dl) return;
	size_t need = xent_dl_encode(dl, NULL, 0u);
	if (!need) {
		xent_dl_free(dl);
		return;
	}
	c->ret [0] = ( uintptr_t ) dl;
	c->ret [1] = ( uint64_t ) need;
}

static void op_dl_copy_free(GxCall *c) {
	XentDl  *dl  = ( XentDl * ) ( uintptr_t ) c->i64 [0];
	uint8_t *dst = ( uint8_t * ) c->ptr [0];
	if (dl && dst && c->u32 [0]) xent_dl_encode(dl, dst, c->u32 [0]);
	if (dl) xent_dl_free(dl);
}

typedef void        (*GxOpFn)(GxCall *c);

static GxOpFn const g_ops [] = {
  [GX_OP_SET_CALLBACKS]       = op_set_callbacks,
  [GX_OP_USE_CTRL]            = op_use_ctrl,
  [GX_OP_APP_CREATE]          = op_app_create,
  [GX_OP_APP_ATTACH_HOST]     = op_app_attach_host,
  [GX_OP_APP_DESTROY_ALL]     = op_app_destroy_all,
  [GX_OP_APP_SET_FOCUS]       = op_app_set_focus,
  [GX_OP_APP_RUN_LOOP]        = op_app_run_loop,
  [GX_OP_APP_REDRAW_NOW]      = op_app_redraw_now,
  [GX_OP_WAKE]                = op_wake,
  [GX_OP_SCENE_NEW]           = op_scene_new,
  [GX_OP_SCENE_FREE]          = op_scene_free,
  [GX_OP_SCENE_ROOT]          = op_scene_root,
  [GX_OP_TXN_BEGIN]           = op_txn_begin,
  [GX_OP_TXN_COMMIT]          = op_txn_commit,
  [GX_OP_TXN_ABORT]           = op_txn_abort,
  [GX_OP_RESULT_DESTROY]      = op_result_destroy,
  [GX_OP_RESULT_CTRL]         = op_result_ctrl,
  [GX_OP_RESULT_SUB]          = op_result_sub,
  [GX_OP_CREATE]              = op_create,
  [GX_OP_SET]                 = op_set,
  [GX_OP_DROP]                = op_drop,
  [GX_OP_MOVE]                = op_move,
  [GX_OP_ON]                  = op_on,
  [GX_OP_OFF]                 = op_off,
  [GX_OP_SET_ITEMS]           = op_set_items,
  [GX_OP_SET_TABS]            = op_set_tabs,
  [GX_OP_SET_SEL_ITEMS]       = op_set_sel_items,
  [GX_OP_SET_SEG_ITEMS]       = op_set_seg_items,
  [GX_OP_SET_NAV]             = op_set_nav,
  [GX_OP_SET_TREE]            = op_set_tree,
  [GX_OP_IMAGE_RESPATH]       = op_image_respath,
  [GX_OP_IMAGE_RESPIXELS]     = op_image_respixels,
  [GX_OP_IMAGE_RESUPDATE]     = op_image_resupdate,
  [GX_OP_IMAGE_RESFREE]       = op_image_resfree,
  [GX_OP_ANIMATIONS_ENABLED]  = op_animations_enabled,
  [GX_OP_SET_ANIMATIONS]      = op_set_animations,
  [GX_OP_SYSTEM_DARK]         = op_system_dark,
  [GX_OP_SET_BACKDROP]        = op_set_backdrop,
  [GX_OP_NAV_TRANSITION]      = op_nav_transition,
  [GX_OP_CATALOG_MIRRORS]     = op_catalog_mirrors,
  [GX_OP_CATALOG_TABSTOP]     = op_catalog_tabstop,
  [GX_OP_CHANNEL_CREATE]      = op_channel_create,
  [GX_OP_CHANNEL_DESTROY]     = op_channel_destroy,
  [GX_OP_CHANNEL_PENDING]     = op_channel_pending,
  [GX_OP_CHANNEL_CLEAR]       = op_channel_clear,
  [GX_OP_CHANNEL_SET]         = op_channel_set,
  [GX_OP_CHANNEL_COMMIT]      = op_channel_commit,
  [GX_OP_DL_BEGIN]            = op_dl_begin,
  [GX_OP_DL_ABORT]            = op_dl_abort,
  [GX_OP_DL_FILL_RECT]        = op_dl_fill_rect,
  [GX_OP_DL_STROKE_RECT]      = op_dl_stroke_rect,
  [GX_OP_DL_FILL_RRECT]       = op_dl_fill_rrect,
  [GX_OP_DL_STROKE_RRECT]     = op_dl_stroke_rrect,
  [GX_OP_DL_FILL_RECT_GRAD]   = op_dl_fill_rect_grad,
  [GX_OP_DL_FILL_ELLIPSE]     = op_dl_fill_ellipse,
  [GX_OP_DL_STROKE_ELLIPSE]   = op_dl_stroke_ellipse,
  [GX_OP_DL_STROKE_LINE]      = op_dl_stroke_line,
  [GX_OP_DL_PATH_BEGIN]       = op_dl_path_begin,
  [GX_OP_DL_PATH_MOVE]        = op_dl_path_move,
  [GX_OP_DL_PATH_LINE]        = op_dl_path_line,
  [GX_OP_DL_PATH_QUAD]        = op_dl_path_quad,
  [GX_OP_DL_PATH_CUBIC]       = op_dl_path_cubic,
  [GX_OP_DL_PATH_ARC]         = op_dl_path_arc,
  [GX_OP_DL_PATH_CLOSE]       = op_dl_path_close,
  [GX_OP_DL_FILL_PATH]        = op_dl_fill_path,
  [GX_OP_DL_FILL_PATH_GRAD]   = op_dl_fill_path_grad,
  [GX_OP_DL_STROKE_PATH]      = op_dl_stroke_path,
  [GX_OP_DL_STROKE_PATH_GRAD] = op_dl_stroke_path_grad,
  [GX_OP_DL_PUSH_CLIP]        = op_dl_push_clip,
  [GX_OP_DL_POP_CLIP]         = op_dl_pop_clip,
  [GX_OP_DL_PUSH_OPACITY]     = op_dl_push_opacity,
  [GX_OP_DL_POP_OPACITY]      = op_dl_pop_opacity,
  [GX_OP_DL_FINISH]           = op_dl_finish,
  [GX_OP_DL_COPY_FREE]        = op_dl_copy_free,
  [GX_OP_APP_CLOSE]           = op_app_close,
  [GX_OP_PROP_DEFAULT]        = op_prop_default,
};

void gx_call(GxCall *c) {
	if (!c || c->op >= ( uint32_t ) (sizeof(g_ops) / sizeof(g_ops [0]))) return;
	if (g_ops [c->op]) g_ops [c->op](c);
}

#ifdef XENT_GO_HOT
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

extern void gxGoHotDrain(void);
extern void gxGoHotExport(GxHotHost *h);
extern bool gxGoHotPreflight(void const *model_data, size_t model_len);
extern void gxGoHotAttach(GxHotHost *h, bool keep);
extern void gxGoHotDetach(GxHotHost *h, bool keep);
extern void gxGoHotFrame(void);

GxHotMod   *gx_hot_mod_table(void) {
	static GxHotMod mod = {
	  .abi          = 1u,
	  .runtime_hash = 0x58454e54474f3033ull,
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
	/* A Go DLL has its own threads from the moment it loads, so the loader must never free it. */
	HMODULE pinned = NULL;
	GetModuleHandleExW(
	  GET_MODULE_HANDLE_EX_FLAG_FROM_ADDRESS | GET_MODULE_HANDLE_EX_FLAG_PIN, ( LPCWSTR ) sym, &pinned
	);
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

static FluxApp *g_hot_flux;

int             gx_hot_run(
  uint16_t const *title, int width, int height, int theme, int backdrop, uint16_t const *module, uint16_t const *build,
  uint16_t const *watch, uint16_t const *build_dir
) {
	FluxApp *flux = flux_app_create(&(FluxAppCfg) {
	  .title    = ( wchar_t const * ) title,
	  .width    = width,
	  .height   = height,
	  .theme    = ( FluxThemeMode ) theme,
	  .backdrop = ( FluxBackdropType ) backdrop,
	});
	if (!flux) return 1;
	flux_controls_all();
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
		if (xhost) flux_host_destroy(xhost);
		flux_app_destroy(flux);
		return 1;
	}
	runner.host.running = true;
	g_hot_flux          = flux;
	flux_app_onframe(flux, hot_frame, &runner);
	flux_app_redraw(flux);
	int code   = flux_app_run(flux);
	g_hot_flux = NULL;
	flux_app_onframe(flux, NULL, NULL);
	flux_hot_loader_stop(loader);
	if (runner.cur) runner.cur->detach(&runner.host, false);
	gx_buf_free(&runner.host.model_data, &runner.host.model_len);
	gx_buf_free(&runner.host.tree_data, &runner.host.tree_len);
	flux_hot_loader_close(loader);
	flux_host_destroy(xhost);
	flux_app_destroy(flux);
	return code;
}

void gx_hot_print(char const *text) { flux_hot_print(text); }

void gx_hot_close(void) {
	if (g_hot_flux) flux_app_invoke(g_hot_flux, close_cb, g_hot_flux);
}
#endif
