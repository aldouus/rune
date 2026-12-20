use crate::{
    ColorSpec, EmbedOptions, EmbedState, NodeId, NodeKind, NodeProps, Patch, PropChange,
    PropsPatch, TransitionSpec, TreeOp, TreeSpec, build_app,
};
use rune::{
    Env, Runtime, Spring,
    motion_gate::{Recording, Run, gate},
};

fn apply(rt: &mut Runtime<EmbedState>, patch: Patch) {
    rt.update_if(|s, tx| s.apply_patch(&patch, tx).unwrap());
}

fn record() -> Recording {
    let (app, handle) = build_app(EmbedOptions::new());
    let root = NodeId(1);
    let tile = NodeId(2);
    handle.replace_tree(TreeSpec::new(root, NodeKind::Col).props(NodeProps {
        w_full: true,
        h_full: true,
        ..Default::default()
    }));
    let mut rt = app.headless_runtime((240., 120.), Env::new(true, 1.));
    rt.frame(0.);
    let mut run = Run::new(rt, 120.);
    run.idle(0.4);
    run.step();
    let props = NodeProps {
        w: Some(60.),
        h: Some(60.),
        fill: Some(ColorSpec::Hex("#5588ee".into())),
        motion: Some(Spring::new(0.3, 0.)),
        offset: Some([20., 20.]),
        transition: Some(TransitionSpec {
            fade: true,
            y: 8.,
            ..Default::default()
        }),
        ..Default::default()
    };
    run.act("insert", |rt| {
        apply(
            rt,
            Patch {
                ops: vec![
                    TreeOp::Animate,
                    TreeOp::Create {
                        id: tile,
                        kind: NodeKind::Box,
                        key: None,
                        props,
                    },
                    TreeOp::InsertChild {
                        parent: root,
                        child: tile,
                        index: None,
                    },
                ],
            },
        )
    });
    run.play(0.8);
    run.act("move", |rt| {
        apply(
            rt,
            Patch {
                ops: vec![
                    TreeOp::Animate,
                    TreeOp::PatchProps {
                        id: tile,
                        patch: PropsPatch {
                            offset: PropChange::Set([120., 20.]),
                            ..Default::default()
                        },
                    },
                ],
            },
        )
    });
    run.play(0.05);
    let (rect, _) = run.rt.presented(&tile.element_key()).unwrap();
    assert!(rect[0] > 20. && rect[0] < 120., "tile jumped to {rect:?}");
    run.play(0.75);
    run.act("remove", |rt| {
        apply(
            rt,
            Patch {
                ops: vec![
                    TreeOp::Animate,
                    TreeOp::Remove {
                        id: tile,
                        recursive: true,
                    },
                ],
            },
        )
    });
    run.play(0.8);
    run.quiet();
    run.play(0.3);
    run.rec
}

#[test]
fn embed_motion_gate() {
    gate(vec![("embed-motion/patch".into(), Box::new(record))], &[]);
}
