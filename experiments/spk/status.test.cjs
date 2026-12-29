// Exercise the packaged UI states without a browser session or external dependencies.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const test = require("node:test");

test("status screen clears diagnostics after denial or connection loss", async () => {
  const elements = {};
  let code = 200;
  let refresh;
  const context = {
    document: {
      getElementById(id) {
        return elements[id] ||= {dataset: {}, addEventListener(event, fn) {refresh = fn;}};
      }
    },
    setTimeout, clearTimeout, AbortController,
    fetch: async (url) => {
      assert.equal(url, "status.cgi");
      if (!code) throw new Error("offline");
      return {ok: code === 200, status: code, json: async () => ({
        version: "0.1.0-1", launches: 3, started: "2026-12-29T11:00:00Z"
      })};
    }
  };
  await vm.runInNewContext(fs.readFileSync("ui/status.js", "utf8"), context);
  assert.equal(elements.headline.textContent, "Service running");
  assert.equal(elements.launches.textContent, 3);
  for (code of [403, 503, 0]) {
    await refresh();
    assert.equal(elements.version.textContent, "—");
    assert.equal(elements.headline.textContent, code === 403 ? "Access denied" : "Status unavailable");
    assert.equal(elements.check.disabled, false);
  }
});
