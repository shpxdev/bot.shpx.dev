// Copyright (C) 2021-2026 Sourav K (souravkl11)
// Modified by shpxdev, 2026: the media engine is now a separate process built from
// source (core/calls/engine), instead of a precompiled WebAssembly module.
//
// Part of Raganork-MD, free software under version 3 of the GNU General Public
// License with additional terms. See the LICENSE and NOTICE files.

const { spawn } = require("child_process");
const { EventEmitter } = require("events");

const MAX_FRAME = 64 << 20;

class MediaEngine extends EventEmitter {
  constructor() {
    super();
    this.child = null;
    this.ready = null;
    this.unavailable = false;
  }

  async available() {
    try {
      await this.ensure();
      return true;
    } catch (err) {
      if (this.unavailable) return false;
      throw err;
    }
  }

  ensure() {
    if (this.child || this.unavailable) return this.ready;
    // the engine gets no environment: it needs none of the bot's secrets
    const child = spawn(process.env.CALL_ENGINE || "call-engine", [], { stdio: ["pipe", "pipe", "inherit"], env: {} });
    this.child = child;
    this.ready = new Promise((resolve, reject) => {
      let buffer = Buffer.alloc(0);
      child.stdout.on("data", (chunk) => {
        buffer = Buffer.concat([buffer, chunk]);
        while (buffer.length >= 4) {
          const headerSize = buffer.readUInt32BE(0);
          if (headerSize > MAX_FRAME) return child.kill();
          if (buffer.length < 8 + headerSize) return;
          const bodySize = buffer.readUInt32BE(4 + headerSize);
          if (bodySize > MAX_FRAME) return child.kill();
          const end = 8 + headerSize + bodySize;
          if (buffer.length < end) return;
          const header = buffer.subarray(4, 4 + headerSize).toString();
          const body = Buffer.from(buffer.subarray(8 + headerSize, end));
          buffer = buffer.subarray(end);
          this._message(header, body, resolve);
        }
      });
      child.stdin.on("error", () => {});
      child.on("error", (err) => {
        this.unavailable = true;
        this.child = null;
        this.emit("log", "warn", `Calls unavailable: ${err.message}`);
        reject(err);
      });
      child.on("exit", (code) => {
        reject(new Error(`call engine exited (${code})`));
        if (this.child === child) this.child = null;
        this.emit("exit", code);
      });
    });
    return this.ready;
  }

  _message(header, body, resolve) {
    let msg;
    try {
      msg = JSON.parse(header);
    } catch {
      return;
    }
    if (msg.type === "ready") resolve();
    else if (msg.type === "event") this.emit("event", msg.callId, msg.event, msg.detail);
    else if (msg.type === "pcm") this.emit("pcm", msg.callId, body);
    else if (msg.type === "video") {
      const { callId, timestamp = 0, orientation = 0 } = msg;
      this.emit("video", callId, { data: body, timestamp, orientation });
    } else if (msg.type === "log") this.emit("log", msg.level, msg.msg);
  }

  post(msg, body = Buffer.alloc(0)) {
    if (!this.child) return;
    const header = Buffer.from(JSON.stringify(msg));
    const sizes = [Buffer.alloc(4), Buffer.alloc(4)];
    sizes[0].writeUInt32BE(header.length);
    sizes[1].writeUInt32BE(body.length);
    this.child.stdin.write(Buffer.concat([sizes[0], header, sizes[1], body]));
  }

  async start(cfg) {
    await this.ensure();
    this.post({ type: "start", cfg });
  }

  stop(callId) {
    this.post({ type: "stop", callId });
  }

  rekey(callId, peerLid) {
    this.post({ type: "rekey", callId, peerLid });
  }

  play(callId, pcm) {
    this.post({ type: "play", callId }, Buffer.from(pcm));
  }

  playVideo(callId, h264) {
    this.post({ type: "playVideo", callId }, Buffer.from(h264));
  }

  clear(callId) {
    this.post({ type: "clear", callId });
  }
}

module.exports = new MediaEngine();
