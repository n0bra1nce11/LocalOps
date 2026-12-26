import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";
import App from "./App";

it("hides sensitive navigation while checking the session", () => {
  const html = renderToStaticMarkup(<App />);
  expect(html).toContain("LocalOps");
  expect(html).toContain("Checking your local session");
  expect(html).not.toContain("Listening ports");
});
