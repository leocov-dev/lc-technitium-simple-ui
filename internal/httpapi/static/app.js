(function () {
  var inflight = false;
  var pollMs = 10000;
  var fastPollMs = 1000;
  var failCount = 0;
  var currentPresets = "";
  var maxBackoffMs = 30000;
  var expiryGraceMs = 30000;
  var disabledUntil = null;
  var actionGeneration = 0;
  var refreshErrorShown = false;
  var messageTimer = null;

  function byId(id) { return document.getElementById(id); }

  function setText(id, value) {
    var node = byId(id);
    if (!node) return;
    var next = value == null ? "-" : String(value);
    if (node.textContent !== next) node.textContent = next;
  }

  function setMessage(kind, text) {
    if (messageTimer) {
      clearTimeout(messageTimer);
      messageTimer = null;
    }
    refreshErrorShown = false;
    var msg = byId("message");
    msg.className = "message show " + (kind || "");
    msg.textContent = text || "";
    if (kind === "ok") {
      messageTimer = setTimeout(function () {
        clearMessage();
      }, 5000);
    }
  }

  function clearMessage() {
    if (messageTimer) {
      clearTimeout(messageTimer);
      messageTimer = null;
    }
    refreshErrorShown = false;
    var msg = byId("message");
    msg.className = "message";
    msg.textContent = "";
  }

  function formatRemaining(sec) {
    if (!sec || sec <= 0) return "0m";
    var m = Math.floor(sec / 60);
    var s = sec % 60;
    return m + "m " + s + "s";
  }

  // Uses the server's remaining seconds so a wrong browser clock does not matter.
  function updateDeadline(enabled, data) {
    var remaining = Number(data.remaining_disable_seconds || 0);
    if (enabled || !data.temporary_disable_till) {
      disabledUntil = null;
    } else if (remaining > 0) {
      disabledUntil = Date.now() + remaining * 1000;
    }
    // Otherwise the timer just expired: keep the old deadline.
  }

  function renderRemaining() {
    var left = disabledUntil === null ? 0 : Math.ceil((disabledUntil - Date.now()) / 1000);
    setText("remaining", formatRemaining(left));
  }

  function renderPresets(presets) {
    var key = (presets || []).join(",");
    if (key === currentPresets) return;
    currentPresets = key;

    var row = byId("preset-row");
    row.innerHTML = "";
    (presets || []).forEach(function (minutes) {
      var btn = document.createElement("button");
      btn.type = "button";
      btn.className = "primary";
      btn.textContent = minutes + " min";
      btn.addEventListener("click", function () { disable(minutes); });
      row.appendChild(btn);
    });
  }

  function renderStatus(data) {
    var enabled = Boolean(data.blocking_enabled);
    setText("blocking-enabled", enabled ? "Enabled" : "Disabled");
    byId("blocking-enabled").className = "status-pill " + (enabled ? "status-ok" : "status-bad");
    updateDeadline(enabled, data);
    renderRemaining();
    renderPresets(data.disable_preset_minutes || []);

    var custom = byId("custom-minutes");
    if (custom) {
      if (String(custom.min) !== String(data.min_disable_minutes)) custom.min = String(data.min_disable_minutes);
      custom.placeholder = "min " + data.min_disable_minutes + ", max " + data.max_disable_minutes;
    }
  }

  function api(path, opts) {
    return fetch(path, opts).then(function (res) {
      return res.json().then(function (body) {
        if (!res.ok || body.ok === false) {
          var msg = (body && body.error && body.error.message) || ("HTTP " + res.status);
          throw new Error(msg);
        }
        return body;
      });
    });
  }

  function loadStatus() {
    if (inflight) return Promise.resolve();
    var generation = actionGeneration;
    return api("/api/status", { method: "GET" }).then(function (body) {
      if (generation !== actionGeneration) return;
      failCount = 0;
      if (refreshErrorShown) clearMessage();
      renderStatus(body.data);
    }).catch(function (err) {
      if (generation !== actionGeneration) return;
      failCount += 1;
      setMessage("err", "Status refresh failed: " + err.message);
      refreshErrorShown = true;
    });
  }

  function setInflight(value) {
    inflight = value;
    document.querySelectorAll("button").forEach(function (btn) { btn.disabled = value; });
  }

  // Bumping actionGeneration discards any poll that started before the action.
  function runAction(path, payload, failPrefix, successText) {
    if (inflight) return Promise.resolve();
    actionGeneration += 1;
    setInflight(true);
    clearMessage();
    var statusKnown = true;
    return api(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    }).then(function (body) {
      statusKnown = Boolean(body.data.status);
      if (statusKnown) renderStatus(body.data.status);
      setMessage("ok", successText(body.data));
    }).catch(function (err) {
      setMessage("err", failPrefix + err.message);
    }).finally(function () {
      setInflight(false);
      if (!statusKnown) return loadStatus();
    });
  }

  function disable(minutes) {
    return runAction("/api/blocking/disable", { minutes: Number(minutes) }, "Disable failed: ", function (data) {
      return "Blocking disabled for " + data.requested_minutes + " minute(s).";
    });
  }

  function restore() {
    return runAction("/api/blocking/restore", {}, "Restore failed: ", function () {
      return "Blocking restored.";
    });
  }

  byId("custom-form").addEventListener("submit", function (e) {
    e.preventDefault();
    var val = Number(byId("custom-minutes").value);
    disable(val);
  });

  byId("restore-btn").addEventListener("click", function () { restore(); });

  function nextPollDelay() {
    if (failCount > 0) return Math.min(failCount * pollMs, maxBackoffMs);
    if (disabledUntil === null) return pollMs;
    var left = disabledUntil - Date.now();
    // Poll quickly around expiry to catch blocking coming back on.
    if (left <= 0) return left > -expiryGraceMs ? fastPollMs : pollMs;
    return Math.min(pollMs, Math.max(left, fastPollMs));
  }

  function schedule() {
    setTimeout(function () {
      loadStatus().finally(schedule);
    }, nextPollDelay());
  }

  setInterval(renderRemaining, 1000);
  loadStatus().finally(schedule);
})();
