use std::collections::BTreeMap;

use bytemuck::{Pod, Zeroable};
use glyphon::{
    Attrs, Buffer, Cache, Color, Family, FontSystem, Metrics, Resolution, Shaping, SwashCache,
    TextAtlas, TextBounds, TextRenderer, Viewport, Weight,
};
use serde::{Deserialize, Serialize};
use wgpu::{
    BindGroup, BindGroupDescriptor, BindGroupEntry, BindGroupLayoutDescriptor,
    BindGroupLayoutEntry, BindingResource, BindingType, BlendState, BufferBindingType,
    BufferUsages, ColorTargetState, ColorWrites, Device, FragmentState, FrontFace,
    MultisampleState, PipelineLayoutDescriptor, PolygonMode, PrimitiveState, PrimitiveTopology,
    Queue, RenderPipeline, RenderPipelineDescriptor, ShaderModuleDescriptor, ShaderSource,
    ShaderStages, TextureFormat, TextureView, VertexBufferLayout, VertexState, VertexStepMode,
    util::{BufferInitDescriptor, DeviceExt},
};

#[derive(Debug, Deserialize, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Size {
    pub width: f32,
    pub height: f32,
}

#[derive(Debug, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct RenderFrame {
    pub viewport: Size,
    pub commands: Vec<RenderCommand>,
}

#[derive(Debug, Deserialize)]
#[serde(tag = "kind")]
pub enum RenderCommand {
    #[serde(rename = "rect", rename_all = "camelCase")]
    Rect {
        x: f32,
        y: f32,
        width: f32,
        height: f32,
        color: String,
        radius: f32,
    },
    #[serde(rename = "text", rename_all = "camelCase")]
    Text {
        text: String,
        x: f32,
        y: f32,
        color: String,
        font_size: f32,
        font_weight: FontWeight,
    },
}

#[derive(Debug, Deserialize)]
#[serde(untagged)]
pub enum FontWeight {
    Number(u16),
    Text(String),
}

impl FontWeight {
    fn value(&self) -> u16 {
        match self {
            Self::Number(value) => *value,
            Self::Text(value) => value.parse().unwrap_or(400),
        }
    }
}

#[derive(Debug, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct TextMetrics {
    pub width: f32,
    pub height: f32,
}

#[repr(C)]
#[derive(Clone, Copy, Pod, Zeroable)]
struct RectVertex {
    position: [f32; 2],
    rect: [f32; 4],
    color: [f32; 4],
    radius: f32,
}

pub struct WgpuRenderer {
    rect_pipeline: RenderPipeline,
    viewport_buffer: wgpu::Buffer,
    viewport_bind_group: BindGroup,
    font_system: FontSystem,
    swash_cache: SwashCache,
    text_viewport: Viewport,
    atlas: TextAtlas,
    text_renderer: TextRenderer,
    scale_factor: f32,
}

impl WgpuRenderer {
    pub fn new(device: &Device, queue: &Queue, format: TextureFormat) -> Self {
        let shader = device.create_shader_module(ShaderModuleDescriptor {
            label: Some("vuedraw rect shader"),
            source: ShaderSource::Wgsl(include_str!("rect.wgsl").into()),
        });
        let viewport_buffer = device.create_buffer(&wgpu::BufferDescriptor {
            label: Some("vuedraw viewport"),
            size: std::mem::size_of::<[f32; 2]>() as u64,
            usage: BufferUsages::UNIFORM | BufferUsages::COPY_DST,
            mapped_at_creation: false,
        });
        let viewport_layout = device.create_bind_group_layout(&BindGroupLayoutDescriptor {
            label: Some("vuedraw viewport layout"),
            entries: &[BindGroupLayoutEntry {
                binding: 0,
                visibility: ShaderStages::VERTEX,
                ty: BindingType::Buffer {
                    ty: BufferBindingType::Uniform,
                    has_dynamic_offset: false,
                    min_binding_size: None,
                },
                count: None,
            }],
        });
        let viewport_bind_group = device.create_bind_group(&BindGroupDescriptor {
            label: Some("vuedraw viewport bind group"),
            layout: &viewport_layout,
            entries: &[BindGroupEntry {
                binding: 0,
                resource: BindingResource::Buffer(viewport_buffer.as_entire_buffer_binding()),
            }],
        });
        let pipeline_layout = device.create_pipeline_layout(&PipelineLayoutDescriptor {
            label: Some("vuedraw rect pipeline layout"),
            bind_group_layouts: &[Some(&viewport_layout)],
            immediate_size: 0,
        });
        let rect_pipeline = device.create_render_pipeline(&RenderPipelineDescriptor {
            label: Some("vuedraw rect pipeline"),
            layout: Some(&pipeline_layout),
            vertex: VertexState {
                module: &shader,
                entry_point: Some("vertex_main"),
                compilation_options: Default::default(),
                buffers: &[Some(VertexBufferLayout {
                    array_stride: std::mem::size_of::<RectVertex>() as u64,
                    step_mode: VertexStepMode::Vertex,
                    attributes: &wgpu::vertex_attr_array![
                        0 => Float32x2,
                        1 => Float32x4,
                        2 => Float32x4,
                        3 => Float32
                    ],
                })],
            },
            fragment: Some(FragmentState {
                module: &shader,
                entry_point: Some("fragment_main"),
                compilation_options: Default::default(),
                targets: &[Some(ColorTargetState {
                    format,
                    blend: Some(BlendState::ALPHA_BLENDING),
                    write_mask: ColorWrites::ALL,
                })],
            }),
            primitive: PrimitiveState {
                topology: PrimitiveTopology::TriangleList,
                strip_index_format: None,
                front_face: FrontFace::Ccw,
                cull_mode: None,
                unclipped_depth: false,
                polygon_mode: PolygonMode::Fill,
                conservative: false,
            },
            depth_stencil: None,
            multisample: MultisampleState::default(),
            multiview_mask: None,
            cache: None,
        });

        let mut font_system = FontSystem::new();
        font_system
            .db_mut()
            .load_font_data(include_bytes!("../assets/Inter_400Regular.ttf").to_vec());
        font_system
            .db_mut()
            .load_font_data(include_bytes!("../assets/Inter_600SemiBold.ttf").to_vec());
        let cache = Cache::new(device);
        let text_viewport = Viewport::new(device, &cache);
        let mut atlas = TextAtlas::new(device, queue, &cache, format);
        let text_renderer =
            TextRenderer::new(&mut atlas, device, MultisampleState::default(), None);

        Self {
            rect_pipeline,
            viewport_buffer,
            viewport_bind_group,
            font_system,
            swash_cache: SwashCache::new(),
            text_viewport,
            atlas,
            text_renderer,
            scale_factor: 1.0,
        }
    }

    pub fn set_scale_factor(&mut self, scale_factor: f32) {
        self.scale_factor = scale_factor.max(0.1);
    }

    pub fn measure_text(&mut self, text: &str, font_size: f32, weight: u16) -> TextMetrics {
        let buffer = self.create_text_buffer(text, font_size, weight);
        let mut width = 0.0f32;
        let mut height = 0.0f32;
        for run in buffer.layout_runs() {
            width = width.max(run.line_w);
            height = height.max(run.line_top + run.line_height);
        }
        TextMetrics {
            width,
            height: height.max(font_size * 1.2),
        }
    }

    pub fn render(
        &mut self,
        device: &Device,
        queue: &Queue,
        encoder: &mut wgpu::CommandEncoder,
        target: &TextureView,
        frame: &RenderFrame,
        physical_size: (u32, u32),
    ) -> Result<(), String> {
        queue.write_buffer(
            &self.viewport_buffer,
            0,
            bytemuck::bytes_of(&[frame.viewport.width, frame.viewport.height]),
        );
        self.text_viewport.update(
            queue,
            Resolution {
                width: physical_size.0,
                height: physical_size.1,
            },
        );

        let mut text_buffers = BTreeMap::new();
        for (index, command) in frame.commands.iter().enumerate() {
            if let RenderCommand::Text {
                text,
                font_size,
                font_weight,
                ..
            } = command
            {
                text_buffers.insert(
                    index,
                    self.create_text_buffer(text, *font_size, font_weight.value()),
                );
            }
        }

        let text_areas = frame
            .commands
            .iter()
            .enumerate()
            .filter_map(|(index, command)| {
                let RenderCommand::Text {
                    x,
                    y,
                    color,
                    font_size,
                    ..
                } = command
                else {
                    return None;
                };
                let rgba = parse_rgba(color);
                Some(glyphon::TextArea {
                    buffer: text_buffers.get(&index)?,
                    left: *x * self.scale_factor,
                    top: (*y - *font_size) * self.scale_factor,
                    scale: self.scale_factor,
                    bounds: TextBounds {
                        left: 0,
                        top: 0,
                        right: physical_size.0 as i32,
                        bottom: physical_size.1 as i32,
                    },
                    default_color: Color::rgba(rgba[0], rgba[1], rgba[2], rgba[3]),
                    custom_glyphs: &[],
                })
            });

        self.text_renderer
            .prepare(
                device,
                queue,
                &mut self.font_system,
                &mut self.atlas,
                &self.text_viewport,
                text_areas,
                &mut self.swash_cache,
            )
            .map_err(|error| error.to_string())?;

        let vertices = rect_vertices(frame);
        let vertex_buffer = (!vertices.is_empty()).then(|| {
            device.create_buffer_init(&BufferInitDescriptor {
                label: Some("vuedraw rect vertices"),
                contents: bytemuck::cast_slice(&vertices),
                usage: BufferUsages::VERTEX,
            })
        });

        let mut pass = encoder.begin_render_pass(&wgpu::RenderPassDescriptor {
            label: Some("vuedraw main pass"),
            color_attachments: &[Some(wgpu::RenderPassColorAttachment {
                view: target,
                depth_slice: None,
                resolve_target: None,
                ops: wgpu::Operations {
                    load: wgpu::LoadOp::Clear(wgpu::Color {
                        r: 0.949,
                        g: 0.957,
                        b: 0.965,
                        a: 1.0,
                    }),
                    store: wgpu::StoreOp::Store,
                },
            })],
            depth_stencil_attachment: None,
            timestamp_writes: None,
            occlusion_query_set: None,
            multiview_mask: None,
        });

        if let Some(vertex_buffer) = &vertex_buffer {
            pass.set_pipeline(&self.rect_pipeline);
            pass.set_bind_group(0, &self.viewport_bind_group, &[]);
            pass.set_vertex_buffer(0, vertex_buffer.slice(..));
            pass.draw(0..vertices.len() as u32, 0..1);
        }
        self.text_renderer
            .render(&self.atlas, &self.text_viewport, &mut pass)
            .map_err(|error| error.to_string())?;
        drop(pass);
        self.atlas.trim();
        Ok(())
    }

    fn create_text_buffer(&mut self, text: &str, font_size: f32, weight: u16) -> Buffer {
        let mut buffer = Buffer::new(&mut self.font_system, Metrics::relative(font_size, 1.2));
        buffer.set_size(None, None);
        buffer.set_text(
            text,
            &Attrs::new()
                .family(Family::Name("Inter"))
                .weight(Weight(weight)),
            Shaping::Advanced,
            None,
        );
        buffer.shape_until_scroll(&mut self.font_system, false);
        buffer
    }
}

fn rect_vertices(frame: &RenderFrame) -> Vec<RectVertex> {
    let mut vertices = Vec::new();
    for command in &frame.commands {
        let RenderCommand::Rect {
            x,
            y,
            width,
            height,
            color,
            radius,
        } = command
        else {
            continue;
        };
        let corners = [
            [*x, *y],
            [*x + width, *y],
            [*x + width, *y + height],
            [*x, *y],
            [*x + width, *y + height],
            [*x, *y + height],
        ];
        for position in corners {
            vertices.push(RectVertex {
                position,
                rect: [*x, *y, *width, *height],
                color: parse_linear_rgba(color),
                radius: *radius,
            });
        }
    }
    vertices
}

fn parse_rgba(value: &str) -> [u8; 4] {
    let hex = value.strip_prefix('#').unwrap_or(value);
    match hex.len() {
        3 => {
            let mut channels = [0u8; 3];
            for (index, channel) in channels.iter_mut().enumerate() {
                let digit = &hex[index..index + 1];
                *channel = u8::from_str_radix(digit, 16).unwrap_or(0) * 17;
            }
            [channels[0], channels[1], channels[2], 255]
        }
        6 => [
            u8::from_str_radix(&hex[0..2], 16).unwrap_or(0),
            u8::from_str_radix(&hex[2..4], 16).unwrap_or(0),
            u8::from_str_radix(&hex[4..6], 16).unwrap_or(0),
            255,
        ],
        _ => [0, 0, 0, 255],
    }
}

fn parse_linear_rgba(value: &str) -> [f32; 4] {
    let rgba = parse_rgba(value);
    let linear = |channel: u8| {
        let value = channel as f32 / 255.0;
        if value <= 0.04045 {
            value / 12.92
        } else {
            ((value + 0.055) / 1.055).powf(2.4)
        }
    };
    [
        linear(rgba[0]),
        linear(rgba[1]),
        linear(rgba[2]),
        rgba[3] as f32 / 255.0,
    ]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_css_hex_colors() {
        assert_eq!(parse_rgba("#fff"), [255, 255, 255, 255]);
        assert_eq!(parse_rgba("#2563eb"), [37, 99, 235, 255]);
    }
}
