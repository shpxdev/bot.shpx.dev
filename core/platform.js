// Copyright (C) 2021-2026 Sourav K (souravkl11)
//
// Part of Raganork-MD, free software under version 3 of the GNU General Public
// License with additional terms. See the LICENSE and NOTICE files.

const path = require("path");
const fs = require("fs");

const ROOT = path.resolve(__dirname, "..");

const LABELS = {
  heroku: "Heroku",
  railway: "Railway",
  koyeb: "Koyeb",
  render: "Render",
  docker: "Docker",
  local: "Other server",
};

const DOCKER_MARKERS = ["/.dockerenv", "/run/.containerenv"];

const has = (env, key) => env[key] !== undefined && env[key] !== "";

function isDocker({ exists = fs.existsSync } = {}) {
  return DOCKER_MARKERS.some((file) => {
    try {
      return Boolean(exists(file));
    } catch (_) {
      return false;
    }
  });
}

function detect({ env = process.env, dir = ROOT, exists = fs.existsSync } = {}) {
  if (has(env, "RENDER_SERVICE_ID")) return "render";
  if (has(env, "RAILWAY_SERVICE_ID")) return "railway";
  if (has(env, "KOYEB_SERVICE_ID")) return "koyeb";
  if (has(env, "DYNO")) return "heroku";
  if (dir.startsWith("/rgnk")) return "koyeb";
  if (dir.startsWith("/skl")) return "heroku";
  if (dir.startsWith("/railway")) return "railway";
  if (has(env, "BOT_DOCKER") || isDocker({ exists })) return "docker";
  return "local";
}

const dirOf = ({ dir: d = ROOT } = {}) => d;

function describe(options) {
  const name = detect(options);
  return {
    name,
    label: LABELS[name],
    isHeroku: name === "heroku",
    isKoyeb: name === "koyeb",
    isRailway: name === "railway",
    isRender: name === "render",
    isDocker: name === "docker",
    // the Dockerfile folder: the container is rebuilt on deploy, so git updates cannot stick
    inKoyebImage: dirOf(options).startsWith("/rgnk"),
    isVPS: name !== "koyeb" && name !== "heroku",
  };
}

module.exports = { detect, describe, isDocker, current: () => describe() };
