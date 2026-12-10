import { describe, expect, test } from "bun:test";
import type { ReactElement } from "react";
import { Link as RouterLink } from "react-router";
import { Link } from "../app/components/site-link";
import { PrefetchLink } from "../app/components/prefetch-link";

type Props = Record<string, unknown>;

describe("the site link", () => {
  describe("with a path", () => {
    test("is the router link, prefetching on intent", () => {
      const link = Link({ to: "/docs/guide" }) as ReactElement<Props>;
      expect(link.type).toBe(RouterLink);
      expect(link.props.prefetch).toBe("intent");
      expect(link.props.to).toBe("/docs/guide");
    });

    test("lets a caller choose another prefetch mode", () => {
      const link = Link({ to: "/docs/guide", prefetch: "none" }) as ReactElement<Props>;
      expect(link.props.prefetch).toBe("none");
    });
  });
});

describe("the link of the fumadocs provider", () => {
  describe("with an internal href", () => {
    test("is the site link to that path, with its attributes, and never forwards the boolean prefetch", () => {
      const link = PrefetchLink({ href: "/docs/guide", prefetch: false, className: "item", "aria-current": "page" }) as ReactElement<Props>;
      expect(link.type).toBe(Link);
      expect(link.props.to).toBe("/docs/guide");
      expect(link.props.className).toBe("item");
      expect(link.props["aria-current"]).toBe("page");
      expect(link.props).not.toHaveProperty("prefetch");
    });

    test("keeps a hash href as it is", () => {
      const link = PrefetchLink({ href: "#install" }) as ReactElement<Props>;
      expect(link.props.to).toBe("#install");
    });
  });

  describe("with no href", () => {
    test("is a plain anchor, not a link to the current page", () => {
      const link = PrefetchLink({ className: "item" }) as ReactElement<Props>;
      expect(link.type).toBe("a");
      expect(link.props).not.toHaveProperty("to");
    });
  });
});
