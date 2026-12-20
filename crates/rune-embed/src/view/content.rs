use super::{EmbedEvent, EmbedState, NodeId, NodeProps, build_text_style};
use crate::{ImageFit, StrokeCap};
use rune::{El, LineCap, Link, Pixels, Shape, Span, SurfaceFit, canvas, el, rich};
use std::sync::Arc;

pub(super) fn image(props: &NodeProps) -> El {
    let Some(buffer) = &props.pixels else {
        return el();
    };
    let pixels = Pixels::from_shared(buffer.width, buffer.height, Arc::clone(&buffer.rgba));
    let fit = match props.image_fit.unwrap_or(ImageFit::Fit) {
        ImageFit::Fit => SurfaceFit::Fit,
        ImageFit::Fill => SurfaceFit::Fill,
        ImageFit::Stretch => SurfaceFit::Stretch,
    };
    el().pixels_fit(&pixels, fit)
}

pub(super) fn vector(props: &NodeProps) -> El {
    let [w, h] = props.view_box.unwrap_or([24., 24.]);
    let mut shape = Shape::new().view_box(w, h);
    for item in props.paths.iter().flatten() {
        let path = rune::shape::Path::from_svg(&item.d);
        if let Some(fill) = super::color(&item.fill) {
            let rule = if item.even_odd {
                rune::shape::FillRule::EvenOdd
            } else {
                rune::shape::FillRule::NonZero
            };
            shape = shape.fill_path_with(&path, rule, fill);
        }
        if let Some(stroke) = super::color(&item.stroke) {
            let cap = match item.cap.unwrap_or(StrokeCap::Round) {
                StrokeCap::Round => LineCap::Round,
                StrokeCap::Butt => LineCap::Butt,
                StrokeCap::Square => LineCap::Square,
            };
            shape = shape.stroke_path(&path, item.width.unwrap_or(1.), cap, stroke);
        }
    }
    canvas(shape)
}

/// Derive offsets from the exact text that will be shaped. Go string indexes
/// and Rust ranges never need to agree on a separate selection representation.
pub(super) fn styled_text(id: NodeId, props: &NodeProps) -> El {
    let mut source = String::new();
    let mut spans = Vec::new();
    let mut links = Vec::new();
    for run in props.spans.iter().flatten() {
        if run.text.is_empty() {
            continue;
        }
        let start = source.len();
        source.push_str(&run.text);
        let mut span = Span::new(start, source.len());
        span.weight = run.weight;
        span.size = run.size;
        span.italic = run.italic;
        span.mono = run.mono;
        span.color = super::color(&run.color);
        span.bg = super::color(&run.background);
        span.underline = super::color(&run.underline);
        spans.push(span);
        if let Some(target) = &run.link {
            links.push(Link::new(start..source.len(), target.as_str()));
        }
    }
    let mut out = rich(source, spans).font(build_text_style(props));
    if !links.is_empty() {
        for link in links {
            out = out.link(link);
        }
        out = out.on_link(move |s: &mut EmbedState, target, tx| {
            s.emit(EmbedEvent::Link {
                id,
                key: s.node_key_owned(id),
                target: target.to_owned(),
            });
            tx.live_only();
        });
    }
    super::apply_text_props(out, props)
}
