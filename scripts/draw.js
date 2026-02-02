function drawClearCanvas() {
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.clearRect(0, 0, canvas.width, canvas.height);
}

function drawRect(x, y, w, h, c) {
  //.. color
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.strokeStyle = `rgba(${c.r}, ${c.g}, ${c.b}, ${c.a / 255})`;
  ctx.strokeRect(x, y, w, h);
}

function drawFillRect(x, y, w, h, c) {
  //.. color
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.fillStyle = `rgba(${c.r}, ${c.g}, ${c.b}, ${c.a / 255})`;
  ctx.fillRect(x, y, w, h);
}

function drawLine(x1, y1, x2, y2, c) {
  //.. color
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.beginPath();
  ctx.moveTo(x1, y1);
  ctx.lineTo(x2, y2);
  ctx.strokeStyle = `rgba(${c.r}, ${c.g}, ${c.b}, ${c.a / 255})`;
  ctx.stroke();
}

function drawCircle(x, y, r, c) {
  //x, y, radius, color
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.beginPath();
  ctx.strokeStyle = `rgba(${c.r}, ${c.g}, ${c.b}, ${c.a / 255})`;
  ctx.arc(x, y, r, 0, 2 * Math.PI);
  ctx.stroke();
}

function drawPartialCircle(x, y, r, s, e, c) {
  //x, y, radius, start, end, color
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.beginPath();
  ctx.fillStyle = `rgba(${c.r}, ${c.g}, ${c.b}, ${c.a / 255})`;
  ctx.arc(x, y, r, s * Math.PI, e * Math.PI);
  ctx.stroke();
}

function drawText(x, y, s, t, c) {
  // x, y, size, text, color
  const canvas = document.getElementById("drawspace");
  const ctx = canvas.getContext("2d");
  ctx.font = `${s}px Arial`;
  ctx.fillStyle = `rgba(${c.r}, ${c.g}, ${c.b}, ${c.a / 255})`;
  ctx.fillText(t, x, y);
}
