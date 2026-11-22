use mimalloc::MiMalloc;
use rayon::prelude::*;
use std::path::PathBuf;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::time::Instant;
use tree_sitter::Parser;

#[global_allocator]
static GLOBAL: MiMalloc = MiMalloc;

fn go_files(root: &str) -> Vec<PathBuf> {
    let mut files: Vec<PathBuf> = ignore::WalkBuilder::new(root)
        .hidden(true)
        .git_ignore(false)
        .filter_entry(|e| {
            let name = e.file_name().to_string_lossy();
            !(name == "testdata"
                || name == "vendor"
                || name == "node_modules"
                || name.starts_with('_'))
                && !(e.depth() > 0 && e.path().is_dir() && e.path().join("go.mod").exists())
        })
        .build()
        .filter_map(Result::ok)
        .filter(|e| e.path().extension().is_some_and(|x| x == "go"))
        .map(|e| e.into_path())
        .collect();
    files.sort();
    files
}

fn main() {
    let root = std::env::args().nth(1).unwrap_or_else(|| ".".into());
    let start = Instant::now();
    let files = go_files(&root);
    let walked = Instant::now();
    let bytes = AtomicUsize::new(0);
    let errors = AtomicUsize::new(0);
    let nodes: usize = files
        .par_iter()
        .map_init(
            || {
                let mut p = Parser::new();
                p.set_language(&tree_sitter_go::LANGUAGE.into())
                    .expect("tree-sitter-go grammar");
                p
            },
            |p, f| {
                let src = std::fs::read(f).unwrap_or_default();
                bytes.fetch_add(src.len(), Ordering::Relaxed);
                let tree = p.parse(&src, None).expect("parser returned no tree");
                if tree.root_node().has_error() {
                    errors.fetch_add(1, Ordering::Relaxed);
                }
                tree.root_node().descendant_count()
            },
        )
        .sum();
    let done = Instant::now();
    println!(
        "treesitter files={} bytes={} nodes={} parse_errors={} walk={:?} parse={:?} total={:?} threads={}",
        files.len(),
        bytes.load(Ordering::Relaxed),
        nodes,
        errors.load(Ordering::Relaxed),
        walked - start,
        done - walked,
        done - start,
        rayon::current_num_threads()
    );
}
