import type { Nodes, Parent, PhrasingContent, Root, RootContent } from "mdast";
import { corpusTitle, corpusUrl, mentions, type Refs } from "../app/lib/corpora";

const skipped = new Set(["link", "linkReference", "inlineCode", "code", "html", "yaml", "mdxJsxTextElement", "mdxJsxFlowElement", "mdxFlowExpression", "mdxTextExpression", "mdxjsEsm"]);

function link(value: string, refs: Refs, lang: "en" | "pt-br", seen: Set<string>, always: boolean): PhrasingContent[] | null {
  const parts = mentions(value, refs, seen, always);
  if (parts.every((p) => typeof p === "string")) return null;
  return parts.map((p): PhrasingContent => {
    if (typeof p === "string") return { type: "text", value: p };
    const ref = refs[p.id]!;
    return {
      type: "mdxJsxTextElement",
      name: "CorpusLink",
      attributes: [
        { type: "mdxJsxAttribute", name: "href", value: corpusUrl(ref) },
        { type: "mdxJsxAttribute", name: "title", value: corpusTitle(ref, lang) },
        { type: "mdxJsxAttribute", name: "lang", value: lang },
      ],
      children: [{ type: "text", value: p.text }],
    } as unknown as PhrasingContent;
  });
}

/** A remark plugin that links the first mention of each benchmark corpus per section to its repository at the pinned commit, and every table cell that is only a corpus name. */
export function remarkCorpusLinks(refs: Refs) {
  return () => (tree: Root, file: { path?: string }) => {
    const lang = file.path?.endsWith(".pt-br.mdx") ? "pt-br" : "en";
    const seen = new Set<string>();
    const visit = (node: Nodes) => {
      if (skipped.has(node.type) || !("children" in node)) return;
      if (node.type === "heading") {
        seen.clear();
        return;
      }
      const parent = node as Parent;
      const label = node.type === "tableCell";
      parent.children = (parent.children as RootContent[]).flatMap((child): RootContent[] => {
        if (child.type !== "text") {
          visit(child);
          return [child];
        }
        return link(child.value, refs, lang, seen, label) ?? [child];
      });
    };
    visit(tree);
  };
}
