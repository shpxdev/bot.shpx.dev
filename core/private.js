// Neutral stub replacing the obfuscated backend module.
// Features that depended on the original author's private backend are disabled.
const unavailable = (name) => async () => {
  throw new Error(`${name}: feature unavailable (private backend removed)`);
};

const explicit = {
  fetchInitialSession: async () => null,
  createAnnouncementFeed: () => ({ refresh() {}, close() {} }),
};

module.exports = new Proxy(explicit, {
  get(target, prop) {
    if (prop in target) return target[prop];
    if (typeof prop === "symbol" || prop === "then" || prop === "__esModule") return undefined;
    return unavailable(String(prop));
  },
});
