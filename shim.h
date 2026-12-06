#ifndef XENT_GO_SHIM_H
#define XENT_GO_SHIM_H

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
	uint32_t    id;
	uint32_t    cause;
	uint64_t    change_src;
	uint64_t    change_rev;
	uint32_t    payload_kind;
	bool        b;
	int32_t     i1;
	int32_t     i2;
	float       f1;
	float       f2;
	float       f3;
	float       f4;
	double      d1;
	uint32_t    u1;
	uint32_t    u2;
	char const *str;
	uint32_t    str_len;
} GxEvent;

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

void            gx_use_module(FluxControlModule const *m);
FluxApp        *gx_app_create(uint16_t const *title, int width, int height, int theme, int backdrop);
XtkHost        *gx_app_attachhost(FluxApp *app);
void            gx_app_destroy_all(FluxApp *app, XtkHost *host);
void            gx_app_setfocus(FluxApp *app, XtkCtrl ctrl);
int             gx_app_run_loop(FluxApp *app, uintptr_t rt_handle);
void            gx_app_redraw_now(FluxApp *app);
bool            gx_wake(FluxApp *app);

XtkScene       *gx_scene_new(XtkHost *host);
void            gx_scene_free(XtkScene *s);
XtkCtrl         gx_scene_root(XtkScene const *s);

XtkTxn         *gx_txn_begin(XtkScene *s);
XtkBatchResult *gx_txn_commit(XtkTxn *txn, int32_t *diag3);
void            gx_txn_abort(XtkTxn *txn);
void            gx_batchresult_destroy(XtkBatchResult *r);
XtkCtrl         gx_result_ctrl(XtkBatchResult const *r, uint32_t local);
XtkSubId        gx_result_sub(XtkBatchResult const *r, uint32_t token);

XtkLocalId      gx_create(
  XtkTxn *txn, uint32_t type, int pk, uint64_t pv, int bk, uint64_t bv, uint32_t count, uint32_t const *ids,
  uint8_t const *kinds, int64_t const *ivals, double const *dvals, char const *blob, uint32_t const *offs,
  uint32_t const *lens
);
bool gx_set(
  XtkTxn *txn, uint64_t ctrl, uint32_t id, int kind, int64_t iv, double dv, char const *ptr, uint32_t len, uint64_t src,
  uint64_t rev
);
bool      gx_drop(XtkTxn *txn, uint64_t ctrl);
bool      gx_move(XtkTxn *txn, uint64_t parent, int ck, uint64_t cv, int bk, uint64_t bv);
XtkSubRef gx_on(XtkTxn *txn, int kind, uint64_t target, uint32_t event, uintptr_t handle);
bool      gx_off(XtkTxn *txn, XtkSubId sub);

bool      gx_setitems(XtkTxn *txn, int kind, uint64_t target, char const *blob, int32_t const *offs, int count);
bool      gx_settabs(
  XtkTxn *txn, int kind, uint64_t target, char const *blob, int32_t const *icon_offs, int32_t const *label_offs,
  int count
);
bool gx_setselitems(
  XtkTxn *txn, int kind, uint64_t target, char const *blob, int32_t const *text_offs, int32_t const *icon_offs,
  uint8_t const *disabled, int count
);
bool gx_setnav(
  XtkTxn *txn, int kind, uint64_t target, uint32_t const *kinds, char const *blob, int32_t const *icon_offs,
  int32_t const *label_offs, int count, int titlebar, int32_t title_off
);
bool gx_settree(
  XtkTxn *txn, int kind, uint64_t target, int count, char const *blob, int32_t const *text_offs,
  int32_t const *icon_offs, uint8_t const *flags, int32_t const *depths
);

uint64_t    gx_image_respath(char const *path);
bool        gx_animations_enabled(void);
void        gx_set_animations(int mode);
bool        gx_system_dark(void);
bool        gx_set_backdrop(FluxApp *app, int backdrop);
int         gx_nav_transition(int prev, int next, int mode);
uint32_t    gx_catalog_mirrors(uint32_t type, uint32_t event, uint32_t *out);
bool        gx_catalog_tabstop(uint32_t type);

XtkChannel *gx_channel_create(XtkScene *s);
void        gx_channel_destroy(XtkChannel *ch);
uint32_t    gx_channel_pending(XtkChannel const *ch);
void        gx_channel_clear(XtkChannel *ch);
bool        gx_channel_set(
  XtkChannel *ch, uint64_t target, uint32_t id, int kind, int64_t iv, double dv, char const *ptr, uint32_t len
);
bool gx_channel_commit(XtkChannel *ch, int32_t *diag3);

void gx_buf_replace(void **dst, size_t *dst_len, void const *src, size_t src_len);
void gx_buf_free(void **dst, size_t *dst_len);

#ifdef XENT_GO_HOT
GxHotMod *gx_hot_mod_table(void);
int       gx_hot_run(
  uint16_t const *title, int width, int height, int theme, int backdrop, uint16_t const *module, uint16_t const *build,
  uint16_t const *watch, uint16_t const *build_dir
);
void gx_hot_print(char const *text);
#endif

#endif
