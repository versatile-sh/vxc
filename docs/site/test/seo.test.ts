import { describe, expect, test } from "bun:test";
import { hreflang, i18n, prefix, translationsListed } from "../app/lib/i18n";
import { addressOf, languagesAt, seo, softwareApplication } from "../app/lib/seo";
import { siteUrl } from "../app/lib/shared";
import { ui } from "../app/lib/ui";
import { member, organization } from "../src/family";

const { sentence } = member("vxc");
const both = { en: `${siteUrl}/docs/guide`, "pt-BR": `${siteUrl}/pt-br/docs/guide`, "x-default": `${siteUrl}/docs/guide` };

function graphOf(tags: ReturnType<typeof seo>) {
  for (const tag of tags) {
    if ("script:ld+json" in tag) return (tag["script:ld+json"] as { "@graph": unknown[] })["@graph"];
  }
  throw new Error("missing JSON-LD");
}

for (const [lang, tongue, locale] of [["en", "en", "en_US"], ["pt-br", "pt", "pt_BR"]] as const) {
  test(`the ${lang} home names the suite and its tools`, () => {
    const tags = seo({ lang, path: "", ...ui[lang].meta, extra: [softwareApplication(lang)] });
    expect(tags).toContainEqual({ property: "og:locale", content: locale });
    expect(tags).toContainEqual({ title: expect.stringContaining("golangci-lint") });
    expect(ui[lang].meta.title).toMatch(/^vxc .*Versatile/);
    expect(ui[lang].meta.description).toStartWith(sentence[tongue]);
    expect(ui[lang].meta.title.length).toBeLessThanOrEqual(60);
    expect(ui[lang].meta.description.length).toBeLessThanOrEqual(160);
    const graph = graphOf(tags);
    expect(graph).toContainEqual(expect.objectContaining({ "@type": ["SoftwareApplication", "SoftwareSourceCode"], name: "vxc", alternateName: ["vxlint", "vxfmt"], description: sentence[tongue] }));
    expect(graph).toContainEqual(expect.objectContaining({ "@type": "WebSite", name: "vxc", url: `${siteUrl}/` }));
    expect(graph).not.toContainEqual(expect.objectContaining({ "@type": "TechArticle" }));
  });

  test(`the ${lang} article uses the canonical URL, the day of its text and the publisher in the same graph`, () => {
    const path = "/docs/guide/linter";
    const url = `${siteUrl}${prefix(lang)}${path}`;
    const tags = seo({ lang, path, title: "Go linter · vxc", description: "Go", doc: { headline: "vxlint", updated: "2026-12-29" } });
    expect(tags).toContainEqual({ property: "og:locale", content: locale });
    expect(tags).toContainEqual({ tagName: "link", rel: "canonical", href: url });
    expect(tags).toContainEqual({ tagName: "link", rel: "alternate", type: "text/markdown", href: `${url}.md` });
    const graph = graphOf(tags);
    expect(graph).toContainEqual(organization);
    expect(graph).toContainEqual(
      expect.objectContaining({ "@type": "TechArticle", headline: "vxlint", description: "Go", url, inLanguage: hreflang[lang], dateModified: "2026-12-29", publisher: { "@id": organization["@id"] } }),
    );
  });
}

describe("what search engines may list", () => {
  test("is every page in English, and the translations only when translationsListed says so", () => {
    for (const lang of i18n.languages) {
      const robots = seo({ lang, path: "/docs/guide", title: "vxc", description: "Go" }).find((tag) => "name" in tag && tag.name === "robots");
      const hidden = lang !== i18n.defaultLanguage && !translationsListed;
      expect(robots).toEqual({ name: "robots", content: hidden ? "noindex, follow" : "index, follow, max-image-preview:large" });
    }
  });

  test("names its languages only when both are listed", () => {
    expect(languagesAt("/docs/guide")).toEqual(translationsListed ? both : {});
    expect(seo({ lang: "en", path: "/docs/guide", title: "vxc", description: "Go" }).filter((tag) => "hrefLang" in tag)).toHaveLength(translationsListed ? 3 : 0);
  });
});

test("the address of the root ends with a slash and no other address does", () => {
  expect(addressOf("en")).toBe(`${siteUrl}/`);
  expect(addressOf("pt-br")).toBe(`${siteUrl}/pt-br`);
  expect(addressOf("en", "/docs/guide")).toBe(`${siteUrl}/docs/guide`);
});
