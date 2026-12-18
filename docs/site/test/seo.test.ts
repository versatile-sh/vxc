import { expect, test } from "bun:test";
import { organization, seo, softwareApplication, website } from "../app/lib/seo";
import { siteUrl } from "../app/lib/shared";
import { ui } from "../app/lib/ui";

function graphOf(tags: ReturnType<typeof seo>) {
  for (const tag of tags) {
    if ("script:ld+json" in tag) return (tag["script:ld+json"] as { "@graph": unknown[] })["@graph"];
  }
  throw new Error("missing JSON-LD");
}

for (const [lang, locale, language, prefix] of [["en", "en_US", "en", ""], ["pt-br", "pt_BR", "pt-BR", "/pt-br"]] as const) {
  test(`the ${lang} home names the suite and its tools`, () => {
    const tags = seo({ lang, path: "", ...ui[lang].meta, extra: [website, softwareApplication(lang)] });
    expect(tags).toContainEqual({ property: "og:locale", content: locale });
    expect(tags).toContainEqual({ title: expect.stringContaining("golangci-lint") });
    expect(tags.filter((tag) => "hrefLang" in tag)).toEqual([]);
    expect(tags.filter((tag) => "name" in tag && tag.name === "robots")).toEqual(lang === "en" ? [] : [{ name: "robots", content: "noindex, follow" }]);
    expect(ui[lang].meta.title).toMatch(/^vxc .*Versatile/);
    expect(ui[lang].meta.description).toContain("versatile.sh");
    expect(ui[lang].meta.title.length).toBeLessThan(60);
    expect(ui[lang].meta.description.length).toBeLessThan(160);
    const graph = graphOf(tags);
    expect(graph).toContainEqual(expect.objectContaining({ "@type": "SoftwareApplication", name: "vxc", alternateName: ["vxlint", "vxfmt"] }));
    expect(graph).toContainEqual(expect.objectContaining({ "@type": "WebSite", name: "vxc", url: siteUrl }));
    expect(graph).not.toContainEqual(expect.objectContaining({ "@type": "TechArticle" }));
  });

  test(`the ${lang} article uses the canonical URL and the publisher in the same graph`, () => {
    const path = "/docs/guide/linter";
    const tags = seo({ lang, path, title: "vxlint", description: "Go" });
    expect(tags).toContainEqual({ property: "og:locale", content: locale });
    const graph = graphOf(tags);
    expect(graph).toContainEqual(organization);
    expect(graph).toContainEqual({
      "@type": "TechArticle",
      headline: "vxlint",
      description: "Go",
      url: `${siteUrl}${prefix}${path}`,
      inLanguage: language,
      publisher: { "@id": organization["@id"] },
    });
  });
}
