"use strict";
/* global importScripts, TraceDecode */

// Decodes debugger chunks off the main thread: fetch the gzip bytes,
// decompress, check the sha256, parse, rebuild the frames. The page asks for
// one chunk at a time and gets back decoded frames (one copy, owned by the
// page from then on).
importScripts("/static/trace-decode.js");

async function gunzip(buffer) {
  const stream = new Blob([buffer]).stream().pipeThrough(new DecompressionStream("gzip"));
  return new Response(stream).arrayBuffer();
}

async function sha256Hex(buffer) {
  const digest = await crypto.subtle.digest("SHA-256", buffer);
  return [...new Uint8Array(digest)].map((b) => b.toString(16).padStart(2, "0")).join("");
}

async function loadChunk({ url, headers, sha }) {
  let plain;
  let gz = null;
  {
    const canGunzip = typeof DecompressionStream === "function";
    const res = await fetch(canGunzip ? url : url + "?plain=1", { headers });
    if (res.status === 410) throw Object.assign(new Error("expired"), { expired: true });
    if (res.status === 429) throw Object.assign(new Error("busy"), { retry: true });
    if (!res.ok) throw new Error(`${res.status}`);
    if (canGunzip) gz = await res.arrayBuffer();
    else plain = await res.arrayBuffer();
  }
  if (!plain) plain = await gunzip(gz);
  if (sha && crypto?.subtle && (await sha256Hex(plain)) !== sha) throw new Error("checksum");
  const chunk = TraceDecode.decodeChunk(JSON.parse(new TextDecoder().decode(plain)));
  return { chunk, compressed: gz };
}

self.onmessage = async (event) => {
  const { id } = event.data;
  try {
    const { chunk, compressed } = await loadChunk(event.data);
    // the compressed bytes go back only when asked for (moved, not copied)
    if (event.data.keepCompressed && compressed) self.postMessage({ id, chunk, compressed }, [compressed]);
    else self.postMessage({ id, chunk });
  } catch (error) {
    self.postMessage({ id, error: error.message, expired: !!error.expired, retry: !!error.retry });
  }
};
