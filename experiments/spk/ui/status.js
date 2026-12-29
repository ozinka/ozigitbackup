"use strict";
const byId = id => document.getElementById(id);
async function check() {
  const button = byId("check");
  const heading = byId("headline");
  button.disabled = true;
  heading.textContent = "Checking service…";
  heading.dataset.state = "";
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 8000);
  let title = "Status unavailable";
  let detail = "Check Package Center and the DSM CGI route. No service state could be verified.";
  try {
    const response = await fetch("status.cgi", {cache: "no-store", signal: controller.signal});
    if (response.status === 403) {
      title = "Access denied";
      detail = "Open this page from the DSM menu as a local administrator. Check your DSM session.";
    } else if (response.status === 503) {
      detail = "Check that the package is running and DSM can read the service status.";
    }
    if (!response.ok) throw new Error();
    const data = await response.json();
    if (!data.version || !Number.isInteger(data.launches) || !Date.parse(data.started)) throw new Error();
    byId("version").textContent = data.version;
    byId("launches").textContent = data.launches;
    byId("start").textContent = new Date(data.started).toLocaleString();
    heading.dataset.state = "ok";
    heading.textContent = "Service running";
    byId("message").textContent = "DSM verified your administrator session and returned the package status.";
  } catch {
    for (const id of ["version", "start", "launches"]) byId(id).textContent = "—";
    heading.textContent = title;
    heading.dataset.state = "error";
    byId("message").textContent = detail;
  } finally {
    clearTimeout(timer);
    button.disabled = false;
  }
}
byId("check").addEventListener("click", check);
check();
