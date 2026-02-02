function enableCanvas() {
  console.log("Canvas Enabled");
}

function printLua(str) {
  console.log(str);
}

function showError(str) {
  console.log(str);
}

async function runClick() {
  console.log("Starting Execution");
  const luascript = editor.getValue();
  try {
    await runLua(luascript);
  } catch (err) {
    showError(err.message);
  }
}

let runState = false;

function stopClick() {
  runState = false;
  stopLua();
}
