struct Viewport {
  size: vec2f,
}

@group(0) @binding(0)
var<uniform> viewport: Viewport;

struct VertexInput {
  @location(0) position: vec2f,
  @location(1) rect: vec4f,
  @location(2) color: vec4f,
  @location(3) radius: f32,
}

struct VertexOutput {
  @builtin(position) position: vec4f,
  @location(0) local_position: vec2f,
  @location(1) rect: vec4f,
  @location(2) color: vec4f,
  @location(3) radius: f32,
}

@vertex
fn vertex_main(input: VertexInput) -> VertexOutput {
  var output: VertexOutput;
  let normalized = input.position / viewport.size;
  output.position = vec4f(normalized.x * 2.0 - 1.0, 1.0 - normalized.y * 2.0, 0.0, 1.0);
  output.local_position = input.position;
  output.rect = input.rect;
  output.color = input.color;
  output.radius = input.radius;
  return output;
}

@fragment
fn fragment_main(input: VertexOutput) -> @location(0) vec4f {
  let center = input.rect.xy + input.rect.zw * 0.5;
  let radius = min(input.radius, min(input.rect.z, input.rect.w) * 0.5);
  let q = abs(input.local_position - center) - (input.rect.zw * 0.5 - vec2f(radius));
  let distance = length(max(q, vec2f(0.0))) + min(max(q.x, q.y), 0.0) - radius;
  let alpha = 1.0 - smoothstep(-0.5, 0.5, distance);
  return vec4f(input.color.rgb, input.color.a * alpha);
}
