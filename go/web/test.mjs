// Node checks the generated Rust export and runs the Go counter with a test
// double for the browser canvas. No DOM or WebGPU is required.
import assert from "node:assert/strict";
import { readFile, stat } from "node:fs/promises";
import { install } from "./bridge.mjs";

const site = new URL("../../target/go-web/site/", import.meta.url);
for (const face of ["Regular", "Medium", "SemiBold"]) {
  assert.ok((await stat(new URL(`Inter-${face}.ttf`, site))).size > 0);
}
const { JsEmbedHost, initSync } = await import(new URL("rune_go.js", site));
initSync({ module: await readFile(new URL("rune_go_bg.wasm", site)) });
assert.equal(typeof JsEmbedHost.prototype.dispatch, "function");
assert.equal(typeof JsEmbedHost.mount_with_ready, "function");
install(JsEmbedHost);
assert.equal(typeof globalThis.runeMount("", "{}", () => {}), "string");

const commands = [];
let freed = false;
install(class {
  static mount_with_ready(canvas, options, receive, ready) {
    const host = new this(canvas, options, receive);
    ready();
    return host;
  }
  constructor(canvas, options, receive) {
    assert.equal(canvas, "rune");
    assert.equal(JSON.parse(options).width, 440);
    this.receive = receive;
  }
  dispatch(raw) {
    if (raw.includes("ack_seq")) assert.match(raw, /"ack_seq":9007199254740993\b/);
    const command = JSON.parse(raw);
    if (command.cmd === "unmount") return false;
    assert.equal(command.cmd, "patch");
    commands.push(command.ops);
    switch (commands.length) {
      case 1: {
        const id = key => command.ops.find(op => op.op === "create" && op.key === key).id;
        this.field = id("name");
        this.receive(JSON.stringify({ type: "press", id: id("add") }));
        break;
      }
      case 2: this.receive(`{"type":"input","id":${this.field},"value":"Go","seq":9007199254740993}`); break;
      case 3: this.receive(JSON.stringify({ type: "submit", id: this.field, value: "Rune" })); break;
      case 4: this.receive('{"type":"unmounted"}'); break;
    }
    return true;
  }
  free() { freed = true; }
});
await import(new URL("wasm_exec.js", site));
const go = new Go();
const { instance } = await WebAssembly.instantiate(await readFile(new URL("app.wasm", site)), go.importObject);
const timeout = setTimeout(() => { throw Error("The counter did not exit"); }, 10000);
const status = await go.run(instance);
clearTimeout(timeout);
assert.equal(status ?? 0, 0);
assert.equal(commands.length, 4);
assert.equal(commands[0].at(-1).op, "set_root");
assert.equal(commands[1][0].text, "1");
assert.equal(commands[2][0].op, "set_value");
assert.equal(commands[3][0].text, "Hello, Rune");
assert.equal(freed, true);
