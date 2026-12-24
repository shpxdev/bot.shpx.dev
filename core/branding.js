// Copyright (C) 2021-2026 Sourav K (souravkl11)
//
// Part of Raganork-MD, free software under version 3 of the GNU General Public
// License with additional terms. See the LICENSE and NOTICE files.

// Default identity of this fork. Every value is only a default: settings saved
// with .setvar (or environment variables) still take precedence at runtime.
const name = "bot.shpx.dev";
const owner = "shpx.dev";
const image = "default";
const stickerEmoji = "😂";

module.exports = {
  name,
  owner,
  image,
  botInfo: `${name};${owner};${image}`,
  stickerData: `${name};${owner};${stickerEmoji}`,
  aliveMessage: `_${name} is alive! (use .setalive help for custom alive msg)_`,
  startMessage: `*_${name} started!_*`,
  updatedMessage: `*_${name} updated to v{}!_*`,
  menuFooter: "{name} · v{version}",
  supportGroup:
    "https://chat.whatsapp.com/LkyzZgUSwKQ0nHaOKNgrq3?s=cl&p=a&iam=2",
  repoUrl: "https://github.com/shpxdev/bot.shpx.dev",
  repoGitUrl: "https://github.com/shpxdev/bot.shpx.dev.git",
  packageJsonUrl:
    "https://raw.githubusercontent.com/shpxdev/bot.shpx.dev/main/package.json",
  stickerPackId: "github.com/shpxdev/bot.shpx.dev",
  stickerAndroidUrl: "https://github.com/shpxdev/bot.shpx.dev/",
  stickerIosUrl: "https://github.com/shpxdev/bot.shpx.dev/",
};
