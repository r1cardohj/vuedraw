use std::{cell::RefCell, rc::Rc, sync::Arc};

use rquickjs::{Context, Function, Object, Runtime};
use vuedraw_renderer_wgpu::{RenderFrame, Size, WgpuRenderer};
use winit::{
    application::ApplicationHandler,
    dpi::LogicalSize,
    event::{ElementState, MouseButton, WindowEvent},
    event_loop::{ActiveEventLoop, EventLoop},
    window::{Window, WindowId},
};

struct NativeState {
    viewport: Size,
    frame: Option<RenderFrame>,
    dirty: bool,
}

struct JsRuntime {
    context: Context,
    _runtime: Runtime,
}

impl JsRuntime {
    fn new(shared: Rc<RefCell<NativeState>>, renderer: Rc<RefCell<WgpuRenderer>>) -> Self {
        let runtime = Runtime::new().expect("create QuickJS runtime");
        let context = Context::full(&runtime).expect("create QuickJS context");
        context
            .with(|ctx| {
                let native = Object::new(ctx.clone())?;

                let viewport_state = Rc::clone(&shared);
                native.set(
                    "getViewport",
                    Function::new(ctx.clone(), move || {
                        serde_json::to_string(&viewport_state.borrow().viewport).unwrap()
                    }),
                )?;

                let text_renderer = Rc::clone(&renderer);
                native.set(
                    "measureText",
                    Function::new(
                        ctx.clone(),
                        move |text: String, font_size: f32, weight: u16| {
                            serde_json::to_string(
                                &text_renderer
                                    .borrow_mut()
                                    .measure_text(&text, font_size, weight),
                            )
                            .unwrap()
                        },
                    ),
                )?;

                let render_state = Rc::clone(&shared);
                native.set(
                    "render",
                    Function::new(
                        ctx.clone(),
                        move |json: String| match serde_json::from_str::<RenderFrame>(&json) {
                            Ok(frame) => {
                                let mut state = render_state.borrow_mut();
                                state.frame = Some(frame);
                                state.dirty = true;
                            }
                            Err(error) => eprintln!("invalid render frame: {error}"),
                        },
                    ),
                )?;

                native.set(
                    "log",
                    Function::new(ctx.clone(), move |level: String, message: String| {
                        eprintln!("[js:{level}] {message}");
                    }),
                )?;

                ctx.globals().set("__vuedrawNative", native)?;
                if let Err(error) = ctx.eval::<(), _>(include_str!("../assets/counter.js")) {
                    eprintln!("JavaScript exception: {:?}", ctx.catch());
                    return Err(error);
                }
                if let Err(error) = ctx.drain_jobs() {
                    eprintln!("QuickJS job failed: {error:?}");
                }
                Ok::<(), rquickjs::Error>(())
            })
            .expect("initialize desktop application");
        Self {
            context,
            _runtime: runtime,
        }
    }

    fn dispatch_click(&self, x: f64, y: f64) {
        self.run(&format!(
            "globalThis.__vuedrawDesktop.dispatchClick({x}, {y})"
        ));
    }

    fn resize(&self) {
        self.run("globalThis.__vuedrawDesktop.resize()");
    }

    fn run(&self, source: &str) {
        self.context
            .with(|ctx| {
                ctx.eval::<(), _>(source)?;
                if let Err(error) = ctx.drain_jobs() {
                    eprintln!("QuickJS job failed: {error:?}");
                }
                Ok::<(), rquickjs::Error>(())
            })
            .unwrap_or_else(|error| eprintln!("JavaScript evaluation failed: {error}"));
    }
}

struct DesktopState {
    window: Arc<Window>,
    surface: wgpu::Surface<'static>,
    config: wgpu::SurfaceConfiguration,
    device: wgpu::Device,
    queue: wgpu::Queue,
    shared: Rc<RefCell<NativeState>>,
    renderer: Rc<RefCell<WgpuRenderer>>,
    js: JsRuntime,
    cursor: (f64, f64),
}

impl DesktopState {
    fn new(event_loop: &ActiveEventLoop) -> Self {
        let window = Arc::new(
            event_loop
                .create_window(
                    Window::default_attributes()
                        .with_title("VueDraw Counter")
                        .with_inner_size(LogicalSize::new(800.0, 600.0)),
                )
                .expect("create desktop window"),
        );
        let physical_size = window.inner_size();
        let scale_factor = window.scale_factor() as f32;
        let mut instance_descriptor = wgpu::InstanceDescriptor::new_with_display_handle_from_env(
            Box::new(event_loop.owned_display_handle()),
        );
        if std::env::var_os("WGPU_BACKEND").is_none() {
            instance_descriptor.backends = wgpu::Backends::GL;
        }
        let instance = wgpu::Instance::new(instance_descriptor);
        let surface = instance
            .create_surface(Arc::clone(&window))
            .expect("create GPU surface");
        let adapter = pollster::block_on(instance.request_adapter(&wgpu::RequestAdapterOptions {
            power_preference: wgpu::PowerPreference::HighPerformance,
            compatible_surface: Some(&surface),
            force_fallback_adapter: false,
            apply_limit_buckets: false,
        }))
        .expect("request GPU adapter");
        eprintln!(
            "wgpu adapter: {} ({:?})",
            adapter.get_info().name,
            adapter.get_info().backend
        );
        let (device, queue) =
            pollster::block_on(adapter.request_device(&wgpu::DeviceDescriptor::default()))
                .expect("request GPU device");
        let config = surface
            .get_default_config(
                &adapter,
                physical_size.width.max(1),
                physical_size.height.max(1),
            )
            .expect("get surface configuration");
        surface.configure(&device, &config);

        let renderer = Rc::new(RefCell::new(WgpuRenderer::new(
            &device,
            &queue,
            config.format,
        )));
        renderer.borrow_mut().set_scale_factor(scale_factor);
        let shared = Rc::new(RefCell::new(NativeState {
            viewport: Size {
                width: physical_size.width as f32 / scale_factor,
                height: physical_size.height as f32 / scale_factor,
            },
            frame: None,
            dirty: false,
        }));
        let js = JsRuntime::new(Rc::clone(&shared), Rc::clone(&renderer));

        Self {
            window,
            surface,
            config,
            device,
            queue,
            shared,
            renderer,
            js,
            cursor: (0.0, 0.0),
        }
    }

    fn resize(&mut self) {
        let size = self.window.inner_size();
        let scale_factor = self.window.scale_factor() as f32;
        self.config.width = size.width.max(1);
        self.config.height = size.height.max(1);
        self.surface.configure(&self.device, &self.config);
        self.renderer.borrow_mut().set_scale_factor(scale_factor);
        {
            let mut shared = self.shared.borrow_mut();
            shared.viewport = Size {
                width: size.width as f32 / scale_factor,
                height: size.height as f32 / scale_factor,
            };
        }
        self.js.resize();
        self.window.request_redraw();
    }

    fn click(&self) {
        self.js.dispatch_click(self.cursor.0, self.cursor.1);
        self.window.request_redraw();
    }

    fn draw(&mut self) {
        if !self.shared.borrow().dirty {
            return;
        }
        let output = match self.surface.get_current_texture() {
            wgpu::CurrentSurfaceTexture::Success(output) => output,
            wgpu::CurrentSurfaceTexture::Timeout | wgpu::CurrentSurfaceTexture::Occluded => return,
            wgpu::CurrentSurfaceTexture::Outdated
            | wgpu::CurrentSurfaceTexture::Suboptimal(_)
            | wgpu::CurrentSurfaceTexture::Lost => {
                self.surface.configure(&self.device, &self.config);
                self.window.request_redraw();
                return;
            }
            wgpu::CurrentSurfaceTexture::Validation => {
                panic!("surface validation failed")
            }
        };
        let frame = {
            let mut shared = self.shared.borrow_mut();
            shared.dirty = false;
            shared.frame.take()
        };
        let Some(frame) = frame else {
            return;
        };
        let target = output
            .texture
            .create_view(&wgpu::TextureViewDescriptor::default());
        let mut encoder = self
            .device
            .create_command_encoder(&wgpu::CommandEncoderDescriptor {
                label: Some("vuedraw frame encoder"),
            });
        self.renderer
            .borrow_mut()
            .render(
                &self.device,
                &self.queue,
                &mut encoder,
                &target,
                &frame,
                (self.config.width, self.config.height),
            )
            .expect("render frame");
        self.queue.submit(Some(encoder.finish()));
        self.queue.present(output);
    }
}

struct DesktopApplication {
    state: Option<DesktopState>,
}

impl ApplicationHandler for DesktopApplication {
    fn resumed(&mut self, event_loop: &ActiveEventLoop) {
        if self.state.is_none() {
            self.state = Some(DesktopState::new(event_loop));
        }
    }

    fn window_event(
        &mut self,
        event_loop: &ActiveEventLoop,
        _window_id: WindowId,
        event: WindowEvent,
    ) {
        let Some(state) = &mut self.state else {
            return;
        };
        match event {
            WindowEvent::CloseRequested => event_loop.exit(),
            WindowEvent::Resized(_) | WindowEvent::ScaleFactorChanged { .. } => state.resize(),
            WindowEvent::CursorMoved { position, .. } => {
                let scale_factor = state.window.scale_factor();
                state.cursor = (position.x / scale_factor, position.y / scale_factor);
            }
            WindowEvent::MouseInput {
                state: ElementState::Released,
                button: MouseButton::Left,
                ..
            } => state.click(),
            WindowEvent::RedrawRequested => state.draw(),
            _ => {}
        }
    }

    fn about_to_wait(&mut self, _event_loop: &ActiveEventLoop) {
        if let Some(state) = &self.state {
            if state.shared.borrow().dirty {
                state.window.request_redraw();
            }
        }
    }
}

fn main() {
    let event_loop = EventLoop::new().expect("create event loop");
    let mut application = DesktopApplication { state: None };
    event_loop
        .run_app(&mut application)
        .expect("run desktop event loop");
}
