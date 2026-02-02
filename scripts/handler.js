function enableCanvas() {
  console.log("Canvas Enabled");
}

function printLua(str) {
  console.log(str);
}

function showError(str) {
  console.log(str);
}

let bytes = 0;
async function fetchWasm() {
  const response = await fetch("LuaPad.wasm");
  bytes = await response.arrayBuffer();
}

async function runClick() {
  console.log("Loading fresh WASM...");

  try {
    let go = new Go();

    const result = await WebAssembly.instantiate(bytes, go.importObject);

    console.log("WASM Loaded, starting execution");
    go.run(result.instance);

    const luascript = editor.getValue();
    await runLua(luascript);
  } catch (err) {
    console.log("WASM crashed:", err);
    showError("WASM crashed: " + (err.message || err));
  }
}

function stopClick() {
  stopLua();
  if (window._lastInterval) {
    clearInterval(window._lastInterval);
    console.log("Intervals cleared");
  }
}
