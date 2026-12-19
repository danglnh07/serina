(function () {
  "use strict";

  const PLAY_KEY = "serina.play.v1";
  const ENGINE_MIN_THINK_MS = 200;
  const SLIDE_DURATION_MS = 180;

  let playColor = "";
  let playMoves = [];
  let playEngineTimeMs = 0;
  let playMaxDepth = 0;
  let playLegal = {};
  let playTurn = "";
  let playGameOver = false;
  let playBusy = false;
  let selectedIndex = null;
  let pendingPromotion = null;
  let pendingSwapAnimate = false;
  let manualEngineSwap = false;
  let engineToken = 0;
  let engineInFlight = false;
  let engineTimer = null;

  function indexToSquare(index) {
    const file = "abcdefgh"[7 - (index % 8)];
    const rank = Math.floor(index / 8) + 1;
    return file + rank;
  }

  function pieceColor(piece) {
    if (!piece) return "";
    return piece === piece.toUpperCase() ? "white" : "black";
  }

  function getPlayArea() {
    return document.getElementById("play-area");
  }

  function readPlayArea() {
    const area = getPlayArea();
    if (!area) {
      playColor = "";
      playMoves = [];
      playEngineTimeMs = 0;
      playMaxDepth = 0;
      playLegal = {};
      playTurn = "";
      playGameOver = false;
      return null;
    }

    playColor = area.dataset.color || "";
    playMoves = area.dataset.moves ? area.dataset.moves.split(",").filter(Boolean) : [];
    playEngineTimeMs = positiveInt(area.dataset.engineTimeMs);
    playMaxDepth = positiveInt(area.dataset.maxDepth);
    playTurn = area.dataset.turn || "";
    playGameOver = area.dataset.gameover === "true";

    const legalNode = area.querySelector("script.play-legal");
    if (legalNode && legalNode.textContent.trim()) {
      try {
        playLegal = JSON.parse(legalNode.textContent);
      } catch (_) {
        playLegal = {};
      }
    } else {
      playLegal = {};
    }
    return area;
  }

  function positiveInt(raw) {
    const value = Number(raw);
    return Number.isFinite(value) && value > 0 ? Math.floor(value) : 0;
  }

  function playConfigValues() {
    const values = {};
    if (playEngineTimeMs > 0) values.engineTimeMs = playEngineTimeMs;
    if (playMaxDepth > 0) values.maxDepth = playMaxDepth;
    return values;
  }

  function savePlayState() {
    if (!playColor) return;
    try {
      const state = Object.assign({ color: playColor, moves: playMoves }, playConfigValues());
      localStorage.setItem(PLAY_KEY, JSON.stringify(state));
    } catch (_) {
      // Local storage can be unavailable in private modes.
    }
  }

  function loadSavedPlay() {
    try {
      const raw = localStorage.getItem(PLAY_KEY);
      if (!raw) return null;
      return JSON.parse(raw);
    } catch (_) {
      return null;
    }
  }

  function clearStorage() {
    try {
      localStorage.removeItem(PLAY_KEY);
    } catch (_) {
      // Ignore storage errors.
    }
    window.location.reload();
  }

  function clearSelection() {
    selectedIndex = null;
    const area = getPlayArea();
    if (!area) return;
    area.querySelectorAll(".square.selected, .square.legal-target, .square.capture-target, .square.drag-over")
      .forEach((el) => el.classList.remove("selected", "legal-target", "capture-target", "drag-over"));
  }

  function selectSquare(index) {
    clearSelection();
    const area = getPlayArea();
    if (!area) return;

    const square = area.querySelector(`.square[data-index="${index}"]`);
    if (!square) return;

    selectedIndex = index;
    square.classList.add("selected");

    const destinations = (playLegal[String(index)] || []).map(Number);
    for (const destination of destinations) {
      const target = area.querySelector(`.square[data-index="${destination}"]`);
      if (!target) continue;
      target.classList.add("legal-target");
      if (target.dataset.piece) {
        target.classList.add("capture-target");
      }
    }
  }

  function squarePiece(index) {
    const area = getPlayArea();
    if (!area) return "";
    const piece = area.querySelector(`.square[data-index="${index}"] .piece`);
    return piece ? piece.dataset.piece : "";
  }

  function submitMove(uci) {
    if (!playColor || playBusy) return;
    playBusy = true;
    pendingSwapAnimate = true;
    clearSelection();

    const request = htmx.ajax("POST", "/play/player-move", {
      values: Object.assign({
        color: playColor,
        moves: playMoves.join(","),
        move: uci,
      }, playConfigValues()),
      target: "#play-area",
      swap: "outerHTML",
    });

    if (request && typeof request.catch === "function") {
      request.catch(() => {
        playBusy = false;
        pendingSwapAnimate = false;
      });
    }
  }

  function attemptMove(from, to) {
    if (!playColor || playGameOver || playBusy || playTurn !== playColor) return;
    if (from === to) {
      clearSelection();
      return;
    }

    const destinations = (playLegal[String(from)] || []).map(Number);
    if (!destinations.includes(to)) return;

    const piece = squarePiece(from);
    if (!piece || pieceColor(piece) !== playColor) return;

    clearSelection();

    const promotes = (piece === "P" && to >= 56) || (piece === "p" && to <= 7);
    if (promotes) {
      pendingPromotion = { from, to };
      showPlayModal("promotion-modal");
      return;
    }

    submitMove(indexToSquare(from) + indexToSquare(to));
  }

  function handlePlaySquareClick(index) {
    if (!playColor || playGameOver || playBusy || playTurn !== playColor) return;

    if (selectedIndex !== null) {
      const destinations = (playLegal[String(selectedIndex)] || []).map(Number);
      if (destinations.includes(index)) {
        const from = selectedIndex;
        attemptMove(from, index);
        return;
      }
    }

    const piece = squarePiece(index);
    if (piece && pieceColor(piece) === playColor) {
      selectSquare(index);
    } else {
      clearSelection();
    }
  }

  function choosePromotion(piece) {
    hidePlayModal("promotion-modal");
    if (!pendingPromotion) return;
    const { from, to } = pendingPromotion;
    pendingPromotion = null;
    submitMove(indexToSquare(from) + indexToSquare(to) + piece);
  }

  function showPlayModal(id) {
    const el = document.getElementById(id);
    if (!el || !window.bootstrap) return;
    window.bootstrap.Modal.getOrCreateInstance(el).show();
  }

  function hidePlayModal(id) {
    const el = document.getElementById(id);
    if (!el || !window.bootstrap) return;
    window.bootstrap.Modal.getOrCreateInstance(el).hide();
  }

  function showGameOverModal() {
    const el = document.getElementById("gameover-modal");
    if (el && window.bootstrap) {
      window.bootstrap.Modal.getOrCreateInstance(el).show();
    }
  }

  function rematchGame() {
    hidePlayModal("gameover-modal");
    if (!playColor) return;
    playBusy = true;
    pendingSwapAnimate = false;
    invalidateEngine();

    const request = htmx.ajax("POST", "/play/new", {
      values: Object.assign({ color: playColor }, playConfigValues()),
      target: "#play-area",
      swap: "outerHTML",
    });
    if (request && typeof request.catch === "function") {
      request.catch(() => {
        playBusy = false;
        pendingSwapAnimate = false;
      });
    }
  }

  function handlePlayClick(event) {
    const retry = event.target.closest("[data-engine-retry]");
    if (retry) {
      startEngineTurn();
      return;
    }

    const promotion = event.target.closest("[data-promotion]");
    if (promotion) {
      choosePromotion(promotion.dataset.promotion);
      return;
    }

    const rematch = event.target.closest("[data-gameover-rematch]");
    if (rematch) {
      rematchGame();
      return;
    }

    const stop = event.target.closest("[data-gameover-stop]");
    if (stop) {
      hidePlayModal("gameover-modal");
      return;
    }

    const square = event.target.closest(".square");
    if (!square) return;
    event.preventDefault();
    handlePlaySquareClick(Number(square.dataset.index));
  }

  function setEngineRetryVisible(visible) {
    const button = document.getElementById("engine-retry");
    if (!button) return;
    button.classList.toggle("d-none", !visible);
    button.disabled = !visible;
  }

  function showEngineThinkingStatus() {
    const badge = document.getElementById("play-status-badge");
    const text = document.getElementById("play-status-text");
    if (badge) {
      badge.className = "badge text-bg-info";
      badge.textContent = "";
      const spinner = document.createElement("span");
      spinner.className = "spinner-border spinner-border-sm me-1";
      spinner.setAttribute("aria-hidden", "true");
      badge.appendChild(spinner);
      badge.appendChild(document.createTextNode("Engine thinking…"));
    }
    if (text) text.textContent = "Engine to move";
  }

  function showEngineErrorStatus() {
    const badge = document.getElementById("play-status-badge");
    const text = document.getElementById("play-status-text");
    if (badge) {
      badge.className = "badge text-bg-danger";
      badge.textContent = "Engine error";
    }
    if (text) text.textContent = "Could not get the engine move";
  }

  function invalidateEngine() {
    engineToken += 1;
    engineInFlight = false;
    if (engineTimer !== null) {
      window.clearTimeout(engineTimer);
      engineTimer = null;
    }
  }

  function prefersReducedMotion() {
    return typeof window.matchMedia === "function" &&
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  }

  function animateLastMove(area) {
    if (!area || prefersReducedMotion()) return;
    const from = Number(area.dataset.lastFrom);
    const to = Number(area.dataset.lastTo);
    if (!Number.isFinite(from) || !Number.isFinite(to) || from < 0 || to < 0 || from === to) {
      return;
    }

    const fromSquare = area.querySelector(`.square[data-index="${from}"]`);
    const toSquare = area.querySelector(`.square[data-index="${to}"]`);
    if (!fromSquare || !toSquare) return;

    const piece = toSquare.querySelector(".piece");
    if (!piece || typeof piece.animate !== "function") return;

    const fromRect = fromSquare.getBoundingClientRect();
    const toRect = toSquare.getBoundingClientRect();
    if (!fromRect.width || !toRect.width) return;

    const dx = fromRect.left - toRect.left;
    const dy = fromRect.top - toRect.top;
    if (dx === 0 && dy === 0) return;

    piece.style.position = "relative";
    piece.style.zIndex = "10";
    const animation = piece.animate(
      [
        { transform: `translate(${dx}px, ${dy}px)` },
        { transform: "translate(0, 0)" },
      ],
      {
        duration: SLIDE_DURATION_MS,
        easing: "cubic-bezier(0.2, 0.8, 0.2, 1)",
      }
    );
    const cleanup = () => {
      piece.style.position = "";
      piece.style.zIndex = "";
    };
    if (animation && animation.finished && typeof animation.finished.then === "function") {
      animation.finished.then(cleanup, cleanup);
    } else {
      window.setTimeout(cleanup, SLIDE_DURATION_MS + 20);
    }
  }

  function finishPlaySwap(options) {
    const animate = Boolean(options && options.animate);
    const startEngine = Boolean(options && options.startEngine);

    const area = readPlayArea();
    if (!area || !playColor) {
      playBusy = false;
      pendingSwapAnimate = false;
      return;
    }

    clearSelection();
    pendingPromotion = null;
    pendingSwapAnimate = false;
    setEngineRetryVisible(false);
    savePlayState();

    if (animate) {
      animateLastMove(area);
    }

    if (playGameOver) {
      requestAnimationFrame(showGameOverModal);
    }

    if (startEngine && !playGameOver && playTurn !== playColor) {
      startEngineTurn();
    } else {
      playBusy = false;
    }
  }

  function startEngineTurn() {
    if (!playColor || playGameOver || playTurn === playColor) {
      playBusy = false;
      return;
    }
    if (engineInFlight) return;

    engineInFlight = true;
    playBusy = true;
    pendingSwapAnimate = false;
    setEngineRetryVisible(false);
    showEngineThinkingStatus();

    const token = ++engineToken;
    const startedAt = performance.now();
    const color = playColor;
    const moves = playMoves.join(",");

    const body = new URLSearchParams();
    body.set("color", color);
    body.set("moves", moves);
    const config = playConfigValues();
    for (const [name, value] of Object.entries(config)) {
      body.set(name, String(value));
    }

    fetch("/play/engine-move", {
      method: "POST",
      headers: {
        "Content-Type": "application/x-www-form-urlencoded; charset=UTF-8",
        "Accept": "text/html",
      },
      body: body.toString(),
    })
      .then(async (response) => {
        const html = await response.text();
        if (!response.ok) {
          let message = "Engine move failed";
          try {
            const payload = JSON.parse(html);
            if (payload.message) message = payload.message;
          } catch (_) {
            if (html.trim()) message = html.trim();
          }
          throw new Error(message);
        }
        return html;
      })
      .then((html) => {
        if (token !== engineToken) return;
        const elapsed = performance.now() - startedAt;
        const remaining = Math.max(0, ENGINE_MIN_THINK_MS - elapsed);
        engineTimer = window.setTimeout(() => {
          engineTimer = null;
          if (token !== engineToken) return;
          engineInFlight = false;
          applyEngineHTML(html);
        }, remaining);
      })
      .catch((error) => {
        if (token !== engineToken) return;
        engineInFlight = false;
        playBusy = false;
        showEngineErrorStatus();
        setEngineRetryVisible(true);
        const message = error && error.message ? error.message : "Engine move failed";
        showToast(message, { label: "Retry", onClick: startEngineTurn });
      });
  }

  function applyEngineHTML(html) {
    const current = getPlayArea();
    if (!current) {
      engineInFlight = false;
      playBusy = false;
      return;
    }

    manualEngineSwap = true;
    try {
      htmx.swap(current, html, { swapStyle: "outerHTML" });
    } catch (_) {
      engineInFlight = false;
      playBusy = false;
      showEngineErrorStatus();
      setEngineRetryVisible(true);
      showToast("Could not update the board", { label: "Retry", onClick: startEngineTurn });
      return;
    } finally {
      manualEngineSwap = false;
    }

    engineInFlight = false;
    finishPlaySwap({ animate: true, startEngine: false });
  }

  function setHidden(form, name, value) {
    const field = form.querySelector(`input[name="${name}"]`);
    if (field) field.value = value;
  }

  function handleDevClick(event, panel) {
    const form = document.getElementById("dev-form");
    if (!form) return;

    const shift = event.target.closest("[data-dev-shift]");
    if (shift) {
      setHidden(form, "operation", "shift");
      setHidden(form, "direction", shift.dataset.direction);
      setHidden(form, "amount", shift.dataset.amount);
      submitForm(form);
      return;
    }

    const flip = event.target.closest("[data-dev-flip]");
    if (flip) {
      setHidden(form, "operation", "flip");
      submitForm(form);
      return;
    }

    const square = event.target.closest(".square");
    if (!square || !panel.contains(square)) return;
    event.preventDefault();
    setHidden(form, "operation", "toggle");
    setHidden(form, "index", square.dataset.index);
    submitForm(form);
  }

  function submitForm(form) {
    if (typeof form.requestSubmit === "function") {
      form.requestSubmit();
    } else {
      form.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    }
  }

  function showToast(message, action) {
    const container = document.getElementById("toast-container");
    if (!container || !window.bootstrap) {
      console.error(message);
      return;
    }

    const el = document.createElement("div");
    el.className = "toast align-items-center text-bg-danger border-0";
    el.setAttribute("role", "alert");
    el.innerHTML = '<div class="d-flex"><div class="toast-body"></div>' +
      '<button type="button" class="btn-close btn-close-white me-2 m-auto" data-bs-dismiss="toast" aria-label="Close"></button></div>';
    el.querySelector(".toast-body").textContent = message;

    if (action && action.label && typeof action.onClick === "function") {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "btn btn-sm btn-outline-light align-self-center me-1";
      button.textContent = action.label;
      button.addEventListener("click", () => {
        window.bootstrap.Toast.getOrCreateInstance(el).hide();
        action.onClick();
      });
      const close = el.querySelector(".btn-close");
      close.parentNode.insertBefore(button, close);
    }

    container.appendChild(el);

    const toast = window.bootstrap.Toast.getOrCreateInstance(el, { delay: 4000 });
    el.addEventListener("hidden.bs.toast", () => el.remove());
    toast.show();
  }

  function handlePlayAreaHtmxSwap(event) {
    if (manualEngineSwap) return;

    const target = event.detail && event.detail.target;
    if (!target) return;
    const isPlayArea = target.id === "play-area" ||
      (typeof target.closest === "function" && target.closest("#play-area"));
    if (!isPlayArea) return;

    invalidateEngine();
    const animate = pendingSwapAnimate;
    pendingSwapAnimate = false;
    finishPlaySwap({ animate, startEngine: true });
  }

  function restorePlay(saved) {
    playBusy = true;
    pendingSwapAnimate = false;
    invalidateEngine();
    const values = {
      color: saved.color,
      moves: saved.moves.join(","),
    };
    if (positiveInt(saved.engineTimeMs) > 0) values.engineTimeMs = positiveInt(saved.engineTimeMs);
    if (positiveInt(saved.maxDepth) > 0) values.maxDepth = positiveInt(saved.maxDepth);
    htmx.ajax("POST", "/play/state", {
      values,
      target: "#play-area",
      swap: "outerHTML",
    });
  }

  function initPlay() {
    const area = getPlayArea();
    if (!area) return;

    const saved = loadSavedPlay();
    if (saved && (saved.color === "white" || saved.color === "black") && Array.isArray(saved.moves)) {
      restorePlay(saved);
    }
  }

  document.addEventListener("click", (event) => {
    const clear = event.target.closest("[data-clear-storage]");
    if (clear) {
      clearStorage();
      return;
    }

    const devPanel = event.target.closest("#dev-panel");
    if (devPanel) {
      handleDevClick(event, devPanel);
      return;
    }

    const playArea = event.target.closest("#play-area");
    if (playArea) {
      handlePlayClick(event);
    }
  });

  document.addEventListener("dragstart", (event) => {
    const area = getPlayArea();
    const piece = event.target.closest(".piece");
    if (!area || !piece || !area.contains(piece)) return;

    if (!playColor || playGameOver || playBusy || playTurn !== playColor ||
        pieceColor(piece.dataset.piece) !== playColor) {
      event.preventDefault();
      return;
    }

    const square = piece.closest(".square");
    if (!square) {
      event.preventDefault();
      return;
    }

    const index = Number(square.dataset.index);
    event.dataTransfer.setData("text/plain", String(index));
    event.dataTransfer.effectAllowed = "move";
    selectSquare(index);
  });

  document.addEventListener("dragover", (event) => {
    const square = event.target.closest("#play-area .square");
    if (!square) return;
    event.preventDefault();
    if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
    square.classList.add("drag-over");
  });

  document.addEventListener("dragleave", (event) => {
    const square = event.target.closest("#play-area .square");
    if (square) square.classList.remove("drag-over");
  });

  document.addEventListener("drop", (event) => {
    const square = event.target.closest("#play-area .square");
    if (!square) return;
    event.preventDefault();
    square.classList.remove("drag-over");

    const from = Number(event.dataTransfer.getData("text/plain"));
    const to = Number(square.dataset.index);
    if (Number.isNaN(from) || Number.isNaN(to)) return;
    attemptMove(from, to);
  });

  document.addEventListener("hidden.bs.modal", (event) => {
    if (event.target && event.target.id === "promotion-modal") {
      pendingPromotion = null;
    }
  });

  document.addEventListener("htmx:afterSwap", handlePlayAreaHtmxSwap);

  document.addEventListener("htmx:responseError", (event) => {
    pendingSwapAnimate = false;
    playBusy = false;
    let message = "Request failed";
    const xhr = event.detail && event.detail.xhr;
    if (xhr && xhr.responseText) {
      try {
        const body = JSON.parse(xhr.responseText);
        if (body.message) message = body.message;
      } catch (_) {
        message = xhr.responseText.trim() || message;
      }
    }

    if (!playColor) {
      try {
        localStorage.removeItem(PLAY_KEY);
      } catch (_) {
        // Ignore storage errors.
      }
    }
    showToast(message);
  });

  document.addEventListener("htmx:sendError", () => {
    pendingSwapAnimate = false;
    playBusy = false;
    showToast("Could not reach the server");
  });

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initPlay);
  } else {
    initPlay();
  }
})();
