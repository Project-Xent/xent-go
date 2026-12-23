#ifndef XENT_GO_SHIM_H
#define XENT_GO_SHIM_H

#include <xent/xent_display.h>
#include <fluxent/flux_app.h>
#include <fluxent/flux_controls.h>
#include <fluxent/flux_host.h>
#include <fluxent/flux_window.h>
#include <xtk/xtk.h>
#include <xtk/xtk_catalog.h>
#include <xtk/xtk_channel.h>
#include <xtk/xtk_scene.h>

#ifdef XENT_GO_HOT
  #include <fluxent/flux_hot.h>
#endif

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

typedef struct GxEvent {
	uint32_t  id;
	uint32_t  cause;
	uint64_t  change_src;
	uint64_t  change_rev;
	uint32_t  payload_kind;
	uint8_t   b;
	uint8_t   pad0 [3];
	int32_t   i1;
	int32_t   i2;
	float     f1;
	float     f2;
	float     f3;
	float     f4;
	double    d1;
	uint32_t  u1;
	uint32_t  u2;
	uintptr_t str;
	uint32_t  str_len;
	uint32_t  pad1;
	uintptr_t ranges;
	uint32_t  ranges_count;
	uint32_t  pad2;
} GxEvent;

typedef enum GxOp
{
	GX_OP_SET_CALLBACKS = 1,
	GX_OP_USE_CTRL,
	GX_OP_APP_CREATE,
	GX_OP_APP_ATTACH_HOST,
	GX_OP_APP_DESTROY_ALL,
	GX_OP_APP_SET_FOCUS,
	GX_OP_APP_RUN_LOOP,
	GX_OP_APP_REDRAW_NOW,
	GX_OP_WAKE,

	GX_OP_SCENE_NEW,
	GX_OP_SCENE_FREE,
	GX_OP_SCENE_ROOT,

	GX_OP_TXN_BEGIN,
	GX_OP_TXN_COMMIT,
	GX_OP_TXN_ABORT,
	GX_OP_RESULT_DESTROY,
	GX_OP_RESULT_CTRL,
	GX_OP_RESULT_SUB,

	GX_OP_CREATE,
	GX_OP_SET,
	GX_OP_DROP,
	GX_OP_MOVE,
	GX_OP_ON,
	GX_OP_OFF,

	GX_OP_SET_ITEMS,
	GX_OP_SET_TABS,
	GX_OP_SET_SEL_ITEMS,
	GX_OP_SET_SEG_ITEMS,
	GX_OP_SET_NAV,
	GX_OP_SET_TREE,

	GX_OP_IMAGE_RESPATH,
	GX_OP_IMAGE_RESPIXELS,
	GX_OP_IMAGE_RESUPDATE,
	GX_OP_IMAGE_RESFREE,
	GX_OP_ANIMATIONS_ENABLED,
	GX_OP_SET_ANIMATIONS,
	GX_OP_SYSTEM_DARK,
	GX_OP_SET_BACKDROP,
	GX_OP_NAV_TRANSITION,
	GX_OP_CATALOG_MIRRORS,
	GX_OP_CATALOG_TABSTOP,

	GX_OP_CHANNEL_CREATE,
	GX_OP_CHANNEL_DESTROY,
	GX_OP_CHANNEL_PENDING,
	GX_OP_CHANNEL_CLEAR,
	GX_OP_CHANNEL_SET,
	GX_OP_CHANNEL_COMMIT,

	GX_OP_DL_BEGIN,
	GX_OP_DL_ABORT,
	GX_OP_DL_FILL_RECT,
	GX_OP_DL_STROKE_RECT,
	GX_OP_DL_FILL_RRECT,
	GX_OP_DL_STROKE_RRECT,
	GX_OP_DL_FILL_RECT_GRAD,
	GX_OP_DL_FILL_ELLIPSE,
	GX_OP_DL_STROKE_ELLIPSE,
	GX_OP_DL_STROKE_LINE,
	GX_OP_DL_PATH_BEGIN,
	GX_OP_DL_PATH_MOVE,
	GX_OP_DL_PATH_LINE,
	GX_OP_DL_PATH_QUAD,
	GX_OP_DL_PATH_CUBIC,
	GX_OP_DL_PATH_ARC,
	GX_OP_DL_PATH_CLOSE,
	GX_OP_DL_FILL_PATH,
	GX_OP_DL_FILL_PATH_GRAD,
	GX_OP_DL_STROKE_PATH,
	GX_OP_DL_STROKE_PATH_GRAD,
	GX_OP_DL_PUSH_CLIP,
	GX_OP_DL_POP_CLIP,
	GX_OP_DL_PUSH_OPACITY,
	GX_OP_DL_POP_OPACITY,
	GX_OP_DL_FINISH,
	GX_OP_DL_COPY_FREE,

	GX_OP_APP_CLOSE,
	GX_OP_PROP_DEFAULT,
} GxOp;

typedef struct GxCall {
	uint32_t  op;
	uint32_t  u32 [4];
	uint32_t  pad0;
	int64_t   i64 [4];
	double    f64 [4];
	float     f32 [12];
	uintptr_t ptr [8];
	uint64_t  ret [2];
} GxCall;

void gx_call(GxCall *c);

typedef struct GxHotHost {
	FluxApp *flux;
	XtkHost *host;
	void    *model_data;
	size_t   model_len;
	void    *tree_data;
	size_t   tree_len;
	bool     running;
} GxHotHost;

typedef struct GxHotMod {
	uint32_t abi;
	uint64_t runtime_hash;
	void     (*drain)(void);
	void     (*export_model)(GxHotHost *h);
	bool     (*preflight)(void const *model_data, size_t model_len);
	void     (*attach)(GxHotHost *h, bool keep);
	void     (*detach)(GxHotHost *h, bool keep);
	void     (*frame)(void);
} GxHotMod;

#ifdef XENT_GO_HOT
void      gx_buf_replace(void **dst, size_t *dst_len, void const *src, size_t src_len);
void      gx_buf_free(void **dst, size_t *dst_len);
GxHotMod *gx_hot_mod_table(void);
int       gx_hot_run(
  uint16_t const *title, int width, int height, int theme, int backdrop, uint16_t const *module, uint16_t const *build,
  uint16_t const *watch, uint16_t const *build_dir
);
void gx_hot_print(char const *text);
void gx_hot_close(void);
#endif

#endif
