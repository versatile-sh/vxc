import { describe, expect, test } from "bun:test";
import type { ReactElement } from "react";
import { Link } from "../app/components/site-link";
import { RouteLink } from "../app/kit/router/route-link";
import { PrefetchLink } from "../app/components/prefetch-link";

type Props = Record<string, unknown>;

describe("the site link", () => {
  test("is the link of the kit, which stays the same element while it loads its page", () => {
    expect(Link).toBe(RouteLink);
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

    test("is a plain anchor for a place on this page", () => {
      const link = PrefetchLink({ href: "#install" }) as ReactElement<Props>;
      expect(link.type).toBe("a");
      expect(link.props.href).toBe("#install");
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
