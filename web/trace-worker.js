"use strict";
/* global importScripts, TraceDecode */

// Decodes debugger chunks off the main thread: fetch the gzip bytes (or take
// them from the browser's own copy), decompress, check the sha256, parse,
// rebuild the frames. The page asks for one chunk at a time and gets back
// decoded frames (one copy, owned by the page from then on), and the gzip
// bytes when it keeps a copy.
importScripts("/static/trace-decode.js");

self.onmessage = async (event) => {
  const { id, ...job } = event.data;
  try {
    const { chunk, compressed } = await TraceDecode.obtain(job);
    // the compressed bytes go back only when asked for (moved, not copied)
    if (compressed) self.postMessage({ id, chunk, compressed }, [compressed]);
    else self.postMessage({ id, chunk });
  } catch (error) {
    self.postMessage({ id, error: error.message, expired: !!error.expired, retry: !!error.retry, checksum: !!error.checksum });
  }
};
