// Scenario clock panel: starts and pauses the simulation through /api/sim/start and /api/sim/stop, with the wall
// seconds per simulated hour, the call seed and the flood call rate. Start sends the form's values; the server keeps
// any it is not sent. The status line refreshes on every step the event stream announces.
import { getJSON, sendJSON } from "./api.js";

export function setupClock(panel, events) {
  const form = panel.querySelector("#clock-form");
  const status = panel.querySelector("#clock-status");
  const show = (clock) => {
    status.textContent = `${clock.running ? "Running" : "Paused"} · ${clock.tickSec} s per simulated hour · ` +
      `simulated ${new Date(clock.simTime).toLocaleString()}`;
  };
  const fill = (clock) => {
    form.tick.value = clock.tickSec;
    form.seed.value = clock.seed;
    form.rate.value = clock.floodCallsPerHour;
  };
  const act = (request) => request.then(show).catch((err) => { status.textContent = err.message; });

  form.addEventListener("submit", (e) => {
    e.preventDefault();
    act(sendJSON("POST", "/api/sim/start", {
      tickSec: Number(form.tick.value), seed: Number(form.seed.value), floodCallsPerHour: Number(form.rate.value),
    }));
  });
  form.querySelector("[data-action=stop]").addEventListener("click", () => act(sendJSON("POST", "/api/sim/stop")));
  events.addEventListener("flood", () => act(getJSON("/api/sim")));
  getJSON("/api/sim").then((clock) => { fill(clock); show(clock); })
    .catch((err) => { status.textContent = err.message; });
}
