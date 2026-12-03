"use strict";
const $ = (id) => document.getElementById(id);

// el builds DOM nodes with text content only; model output is never parsed as HTML.
function el(tag, attrs = {}, ...children) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v);
  n.append(...children.filter((c) => c !== null).map((c) => (c instanceof Node ? c : String(c))));
  return n;
}
const frac = (n, d) => (d ? `${n}/${d} (${((100 * n) / d).toFixed(1)}%)` : "0/0");

async function api(path, body) {
  const res = await fetch(path, body ? { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) } : undefined);
  const data = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function table(head, rows) {
  return el("div", { class: "scroll" }, el("table", {},
    el("thead", {}, el("tr", {}, ...head.map((h) => el("th", {}, h)))),
    el("tbody", {}, ...rows.map((r) => el("tr", {}, ...r.map((c) => el("td", {}, c)))))));
}

function verdict(model, pairId) {
  const p = model.pair_results.find((x) => x.pair_id === pairId);
  return el("span", { class: p.passed ? "pass" : "failv" }, p.passed ? "PAIR PASSED" : "PAIR FAILED");
}

function answerCell(model, taskId) {
  const r = model.records.find((x) => x.task_id === taskId);
  const raw = r.raw_response.length > 300 ? r.raw_response.slice(0, 300) + "…" : r.raw_response;
  const shown = r.status === "provider_error" ? r.error : r.choice || `"${raw}"`;
  return el("span", { class: r.status === "correct" ? "pass" : "failv" }, `${shown} · ${r.status.replace("_", " ")}`);
}

function renderPairs(pairs, report) {
  $("pairs").replaceChildren(...pairs.map((p) => {
    const images = el("div", { class: "images" }, ...p.cases.map((c, i) => el("figure", {},
      el("a", { href: c.image_url, target: "_blank" }, el("img", { src: c.image_url, alt: `Image ${i + 1} of pair ${p.pair_id}` })),
      el("figcaption", {}, `Image ${i + 1} · expected `, el("strong", {}, c.expected)))));
    const rows = report ? report.models.map((m) => [
      m.mock ? `${m.model} (scripted)` : m.model,
      answerCell(m, p.cases[0].task_id), answerCell(m, p.cases[1].task_id), verdict(m, p.pair_id)]) : [];
    return el("article", {},
      el("h2", {}, `${p.family.replaceAll("_", " ").replace(/^./, (c) => c.toUpperCase())} · ${p.pair_id}`),
      el("p", { class: "question" }, p.question),
      el("p", { class: "muted" }, `Changed between images: ${p.changed}. Expected answers are shown to you only; models receive the image and question.`),
      images,
      report ? table(["Model", "Image 1", "Image 2", "Pair"], rows) : null);
  }));
}

function renderReport(data) {
  const r = data.report;
  const rows = [];
  for (const m of r.models) {
    rows.push([m.model, "all", frac(m.cases.correct, m.cases.total), frac(m.pairs.passed, m.pairs.total), m.cases.invalid, m.cases.provider_errors]);
    for (const f of m.families) rows.push([m.model, f.family, frac(f.cases.correct, f.cases.total), frac(f.pairs.passed, f.pairs.total), f.cases.invalid, f.cases.provider_errors]);
  }
  $("results").replaceChildren(
    el("p", { class: `banner ${r.source}` }, r.notice),
    r.answer_mode ? el("p", {}, `Answer mode: ${r.answer_mode}`) : el("p", { class: "muted" }, "Answer format applies to live runs only."),
    table(["Model", "Scope", "Case accuracy", "Paired accuracy", "Invalid", "Provider errors"], rows),
    el("p", {}, el("a", { href: data.download_json }, "Download run (JSON)"), " · ", el("a", { href: data.download_markdown }, "Download summary (Markdown)")));
}

$("controls").addEventListener("submit", async (e) => {
  e.preventDefault();
  const action = e.submitter ? e.submitter.dataset.action : "generate";
  const f = new FormData(e.target);
  const body = { family: f.get("family"), seed: Number(f.get("seed")), pairs: Number(f.get("pairs")), difficulty: f.get("difficulty"), answer_mode: f.get("answer_mode") };
  const buttons = [...e.target.querySelectorAll("button")];
  const before = buttons.map((b) => b.disabled);
  buttons.forEach((b) => (b.disabled = true));
  $("status").textContent = action === "live" ? "Calling both models on identical images…" : "Working…";
  $("results").replaceChildren();
  $("pairs").replaceChildren();
  try {
    if (action === "generate") {
      const data = await api("/api/cases", body);
      renderPairs(data.pairs, null);
      $("results").replaceChildren(el("p", {}, el("a", { href: data.download_url }, "Download generated cases (ZIP, includes private answer key)")));
    } else {
      const data = await api("/api/runs", { ...body, mode: action });
      renderReport(data);
      renderPairs(data.pairs, data.report);
    }
    $("status").textContent = "";
  } catch (err) {
    $("status").textContent = `Error: ${err.message}`;
  } finally {
    buttons.forEach((b, i) => (b.disabled = before[i]));
  }
});

api("/api/config").then((c) => {
  $("liveBtn").disabled = !c.live_configured;
  $("liveInfo").textContent = c.live_configured
    ? `Live models: ${c.models.join(" vs ")} · Vertex AI location ${c.location}`
    : `Offline mode: live comparison disabled (${c.live_reason}). Mock evaluation needs no credentials.`;
}).catch((e) => ($("liveInfo").textContent = e.message));
