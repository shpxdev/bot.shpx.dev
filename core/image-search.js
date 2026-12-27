// Copyright (C) 2021-2026 Sourav K (souravkl11)
//
// Part of Raganork-MD, free software under version 3 of the GNU General Public
// License with additional terms. See the LICENSE and NOTICE files.

const { derived } = require("./config/derived");
const { isGroupJid } = require("./pipeline/group-access");

// stored as a comma separated list of groups where image search is allowed without safesearch
function parseOffChats(raw) {
  const chats = new Set();
  for (const entry of typeof raw === "string" ? raw.split(",") : []) {
    const jid = entry.trim();
    if (isGroupJid(jid)) chats.add(jid);
  }
  return chats;
}

const formatOffChats = (chats) => [...chats].join(",");

const offChats = derived("IMG_SAFESEARCH_OFF", parseOffChats);

// safe search is the default everywhere; only listed groups opt out
const safeSearchFor = (jid) => !(typeof jid === "string" && offChats().has(jid));

function setSafeSearch(raw, jid, on) {
  const chats = parseOffChats(raw);
  if (on) chats.delete(jid);
  else if (isGroupJid(jid)) chats.add(jid);
  return formatOffChats(chats);
}

module.exports = {
  parseOffChats,
  formatOffChats,
  safeSearchFor,
  setSafeSearch,
};
