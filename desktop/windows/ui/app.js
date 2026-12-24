"use strict";
const $ = (id) => document.getElementById(id);
const send = (message) => chrome.webview.postMessage(message);
let state = {};

function show(next) {
  const first = !state.view;
  state = next;
  $("message").hidden = !state.message;
  $("message").textContent = state.message;
  $("message").classList.toggle("problem", state.problem);
  $("choose").hidden = state.view !== "choose";
  $("work").hidden = state.view !== "work";
  if (first) $("address").value = state.address;
  if (state.view === "work") showWork(state.work);
  if (state.confirm && !$("insecure").open) $("insecure").showModal();
}

function showWork(work) {
  $("title").textContent = work.title;
  $("steps").replaceChildren(...work.steps.map((step, i) => {
    const li = document.createElement("li");
    li.textContent = step;
    li.className = i < work.current ? "done" : i > work.current ? "" : work.failed ? "bad" : "now";
    if (i === work.current) li.setAttribute("aria-current", "step");
    return li;
  }));
  $("docker").hidden = !work.needsDocker;
  $("retry").hidden = !work.failed;
  $("retry").classList.toggle("primary", !work.needsDocker);
  $("back").textContent = work.failed ? "Back" : "Cancel";
  showTime();
  const log = $("log");
  const atEnd = log.scrollTop + log.clientHeight >= log.scrollHeight - 20;
  log.textContent = work.log;
  if (atEnd) log.scrollTop = log.scrollHeight;
}

function showTime() {
  if (state.view !== "work") return;
  const { failed, hint, since } = state.work;
  const minutes = Math.floor((Date.now() - since) / 60000);
  $("hint").textContent = failed ? "" : hint + (minutes ? ` Running for ${minutes} min.` : "");
}
setInterval(showTime, 5000);

$("local").addEventListener("submit", (e) => { e.preventDefault(); send({ do: "local" }); });
$("connect").addEventListener("submit", (e) => { e.preventDefault(); send({ do: "connect", address: $("address").value }); });
$("demo").addEventListener("click", () => send({ do: "demo" }));
$("docker").addEventListener("click", () => send({ do: "docker" }));
$("retry").addEventListener("click", () => send({ do: "local" }));
$("back").addEventListener("click", () => send({ do: "back" }));
$("insecure").addEventListener("close", () => {
  if ($("insecure").returnValue === "continue") send({ do: "connect", address: state.confirm, confirmed: true });
  else send({ do: "back" });
  $("insecure").returnValue = "";
});
// Links and files dropped on this page must not open in the window.
for (const type of ["dragover", "drop"]) addEventListener(type, (e) => e.preventDefault());
chrome.webview.addEventListener("message", (e) => show(e.data));
send({ do: "hello" });
