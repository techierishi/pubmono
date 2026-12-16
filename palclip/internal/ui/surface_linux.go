//go:build linux && !android

package ui

/*
#cgo linux pkg-config: egl wayland-egl wayland-client
#cgo CFLAGS: -DEGL_NO_X11

#include <EGL/egl.h>
#include <EGL/eglext.h>
#include <wayland-client.h>
#include <wayland-egl.h>
#include <string.h>

typedef struct {
	EGLDisplay dpy;
	EGLConfig  cfg;
	EGLContext ctx;
	EGLSurface surf;
	struct wl_egl_window *wl_win;
	struct wl_surface *wl_surf;
	int width;
	int height;
} pal_egl_state;

static int pal_egl_init(pal_egl_state *s, void *wl_display, void *wl_surf, int width, int height) {
	memset(s, 0, sizeof(*s));
	s->wl_surf = (struct wl_surface *)wl_surf;
	s->width = width > 0 ? width : 480;
	s->height = height > 0 ? height : 580;

	s->dpy = eglGetDisplay((EGLNativeDisplayType)wl_display);
	if (s->dpy == EGL_NO_DISPLAY) {
		return -1;
	}
	EGLint major = 0, minor = 0;
	if (!eglInitialize(s->dpy, &major, &minor)) {
		return -2;
	}
	if (!eglBindAPI(EGL_OPENGL_ES_API)) {
		return -3;
	}

	const char *exts = eglQueryString(s->dpy, EGL_EXTENSIONS);
	int has_srgb = (major > 1 || minor >= 5) || (exts && strstr(exts, "EGL_KHR_gl_colorspace") != NULL);

	EGLint cfg_attribs[] = {
		EGL_RENDERABLE_TYPE, EGL_OPENGL_ES2_BIT,
		EGL_SURFACE_TYPE, EGL_WINDOW_BIT,
		EGL_RED_SIZE, 8,
		EGL_GREEN_SIZE, 8,
		EGL_BLUE_SIZE, 8,
		EGL_ALPHA_SIZE, 8,
		EGL_CONFIG_CAVEAT, EGL_NONE,
		EGL_NONE
	};
	EGLint num_cfg = 0;
	if (!eglChooseConfig(s->dpy, cfg_attribs, &s->cfg, 1, &num_cfg) || num_cfg == 0) {
		return -4;
	}

	EGLint ctx_attribs_3[] = { EGL_CONTEXT_CLIENT_VERSION, 3, EGL_NONE };
	s->ctx = eglCreateContext(s->dpy, s->cfg, EGL_NO_CONTEXT, ctx_attribs_3);
	if (s->ctx == EGL_NO_CONTEXT) {
		EGLint ctx_attribs_2[] = { EGL_CONTEXT_CLIENT_VERSION, 2, EGL_NONE };
		s->ctx = eglCreateContext(s->dpy, s->cfg, EGL_NO_CONTEXT, ctx_attribs_2);
	}
	if (s->ctx == EGL_NO_CONTEXT) {
		return -5;
	}

	s->wl_win = wl_egl_window_create(s->wl_surf, s->width, s->height);
	if (!s->wl_win) {
		eglDestroyContext(s->dpy, s->ctx);
		s->ctx = EGL_NO_CONTEXT;
		return -6;
	}

	if (has_srgb) {
		EGLint srgb_attribs[] = { EGL_GL_COLORSPACE_KHR, EGL_GL_COLORSPACE_SRGB_KHR, EGL_NONE };
		s->surf = eglCreateWindowSurface(s->dpy, s->cfg, (EGLNativeWindowType)s->wl_win, srgb_attribs);
	}
	if (s->surf == EGL_NO_SURFACE) {
		s->surf = eglCreateWindowSurface(s->dpy, s->cfg, (EGLNativeWindowType)s->wl_win, NULL);
	}
	if (s->surf == EGL_NO_SURFACE) {
		wl_egl_window_destroy(s->wl_win);
		s->wl_win = NULL;
		eglDestroyContext(s->dpy, s->ctx);
		s->ctx = EGL_NO_CONTEXT;
		return -7;
	}

	if (!eglMakeCurrent(s->dpy, s->surf, s->surf, s->ctx)) {
		eglDestroySurface(s->dpy, s->surf);
		s->surf = EGL_NO_SURFACE;
		wl_egl_window_destroy(s->wl_win);
		s->wl_win = NULL;
		eglDestroyContext(s->dpy, s->ctx);
		s->ctx = EGL_NO_CONTEXT;
		return -8;
	}
	eglSwapInterval(s->dpy, 0);
	wl_surface_set_opaque_region(s->wl_surf, NULL);
	return 0;
}

static void pal_egl_resize_and_clear_opaque(pal_egl_state *s, int width, int height) {
	if (width > 0 && height > 0 && (width != s->width || height != s->height)) {
		s->width = width;
		s->height = height;
		if (s->wl_win) {
			wl_egl_window_resize(s->wl_win, width, height, 0, 0);
		}
	}
	if (s->wl_surf) {
		wl_surface_set_opaque_region(s->wl_surf, NULL);
	}
}

static int pal_egl_make_current(pal_egl_state *s) {
	if (!s->dpy || s->surf == EGL_NO_SURFACE || s->ctx == EGL_NO_CONTEXT) {
		return 0;
	}
	return eglMakeCurrent(s->dpy, s->surf, s->surf, s->ctx) ? 1 : 0;
}

static void pal_egl_swap(pal_egl_state *s) {
	if (s->dpy && s->surf != EGL_NO_SURFACE) {
		eglSwapBuffers(s->dpy, s->surf);
	}
}

static void pal_egl_destroy(pal_egl_state *s) {
	if (s->dpy) {
		eglMakeCurrent(s->dpy, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
		if (s->surf != EGL_NO_SURFACE) {
			eglDestroySurface(s->dpy, s->surf);
			s->surf = EGL_NO_SURFACE;
		}
		if (s->wl_win) {
			wl_egl_window_destroy(s->wl_win);
			s->wl_win = NULL;
		}
		if (s->ctx != EGL_NO_CONTEXT) {
			eglDestroyContext(s->dpy, s->ctx);
			s->ctx = EGL_NO_CONTEXT;
		}
	}
	s->wl_surf = NULL;
}
*/
import "C"

import (
	"image"
	"image/color"
	"os"
	"runtime"

	"palclip/pkg/util"

	"gioui.org/app"
	"gioui.org/gpu"
	"gioui.org/op"
)

const windowCornerRadiusDp = 12

type platformSurface struct {
	win        *app.Window
	custom     bool
	ready      bool
	egl        C.pal_egl_state
	g          gpu.GPU
	lastSize   image.Point
	threadLock bool
}

func useWaylandCustomRenderer() bool {
	return os.Getenv("WAYLAND_DISPLAY") != ""
}

func platformWindowOptions() []app.Option {
	if useWaylandCustomRenderer() {
		return []app.Option{app.CustomRenderer(true)}
	}
	return nil
}

func newPlatformSurface(w *app.Window) *platformSurface {
	custom := useWaylandCustomRenderer()
	if custom {
		runtime.LockOSThread()
	}
	return &platformSurface{
		win:        w,
		custom:     custom,
		threadLock: custom,
	}
}

func (p *platformSurface) teardown() {
	if p.g != nil {
		if p.ready {
			C.pal_egl_make_current(&p.egl)
		}
		p.g.Release()
		p.g = nil
	}
	if p.ready {
		C.pal_egl_destroy(&p.egl)
		p.ready = false
	}
}

func (p *platformSurface) handleClosing() {
	p.teardown()
}

func (p *platformSurface) release() {
	p.teardown()
	if p.threadLock {
		runtime.UnlockOSThread()
		p.threadLock = false
	}
}

func (p *platformSurface) handleViewEvent(ev app.ViewEvent) {
	if !p.custom {
		return
	}
	wlEv, ok := ev.(app.WaylandViewEvent)
	if !ok {
		return
	}
	if !wlEv.Valid() {
		// On Wayland, invalid ViewEvent is delivered after w.close() frees wl_display,
		// so teardown() must have run on ClosingEvent; clear state without touching wl_display.
		p.ready = false
		p.g = nil
		return
	}

	w, h := p.lastSize.X, p.lastSize.Y
	if w <= 0 || h <= 0 {
		w, h = 480, 580
	}
	if rc := C.pal_egl_init(&p.egl, wlEv.Display, wlEv.Surface, C.int(w), C.int(h)); rc != 0 {
		util.GetLogInstance().Error().Int("rc", int(rc)).Msg("Wayland EGL init failed")
		return
	}
	g, err := gpu.New(gpu.OpenGL{})
	if err != nil {
		util.GetLogInstance().Error().Err(err).Msg("gpu.New(OpenGL) failed")
		C.pal_egl_destroy(&p.egl)
		return
	}
	p.g = g
	p.ready = true
	p.win.Invalidate()
}

func (p *platformSurface) render(e app.FrameEvent, ops *op.Ops) {
	p.lastSize = e.Size
	if !p.custom {
		e.Frame(ops)
		return
	}
	if !p.ready || p.g == nil {
		e.Frame(ops)
		return
	}
	if C.pal_egl_make_current(&p.egl) == 0 {
		e.Frame(ops)
		return
	}
	C.pal_egl_resize_and_clear_opaque(&p.egl, C.int(e.Size.X), C.int(e.Size.Y))
	p.g.Clear(color.NRGBA{A: 0, R: 0, G: 0, B: 0})
	if err := p.g.Frame(ops, gpu.OpenGLRenderTarget{}, e.Size); err != nil {
		util.GetLogInstance().Warn().Err(err).Msg("gpu.Frame error")
	}
	e.Frame(ops)
	C.pal_egl_swap(&p.egl)
}
