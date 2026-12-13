// Smoke test: load core modules and every plugin offline (no WhatsApp connection).
const path = require("path");
const fs = require("fs");

const root = process.cwd();
const { setCurrentSource } = require(path.join(root, "core/plugins/registry"));

const failures = [];

for (const mod of ["core/auth", "core/session/manager", "core/app"]) {
  try {
    require(path.join(root, mod));
  } catch (e) {
    failures.push(`${mod}: ${String(e.message).split("\n")[0]}`);
  }
}

const files = fs.readdirSync(path.join(root, "plugins")).filter((f) => f.endsWith(".js"));
for (const f of files) {
  const abs = path.join(root, "plugins", f);
  setCurrentSource(abs);
  try {
    require(abs);
  } catch (e) {
    failures.push(`plugins/${f}: ${String(e.message).split("\n")[0]}`);
  } finally {
    setCurrentSource(null);
  }
}

console.log(`plugins loaded: ${files.length - failures.filter((x) => x.startsWith("plugins/")).length}/${files.length}`);
if (failures.length) {
  console.error("FAILURES:");
  failures.forEach((x) => console.error("  - " + x));
  process.exit(1);
}
console.log("smoke test OK");
process.exit(0);
