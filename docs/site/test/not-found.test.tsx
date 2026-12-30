import { expect, test } from "bun:test";
import { renderToString } from "react-dom/server";
import { createMemoryRouter, RouterProvider } from "react-router";
import { ErrorBoundary, HydrateFallback } from "../app/root";
import NotFound from "../app/routes/not-found";

test("the fallback, loader 404 and catch-all render the same search metadata once", () => {
  const error = { status: 404, statusText: "Not Found", internal: false, data: null };
  for (const element of [<HydrateFallback />, <ErrorBoundary error={error} params={{}} />, <NotFound />]) {
    const router = createMemoryRouter([{ path: "*", element }]);
    const html = renderToString(<RouterProvider router={router} />);
    expect(html.match(/<title>Page not found · vxc<\/title>/g)).toHaveLength(1);
    expect(html.match(/<meta name="robots" content="noindex"\/>/g)).toHaveLength(1);
  }
});

test("a page that shows only what happened has no footer to scroll to", () => {
  const router = createMemoryRouter([{ path: "*", element: <NotFound /> }]);
  expect(renderToString(<RouterProvider router={router} />)).not.toContain("k-footer");
});
