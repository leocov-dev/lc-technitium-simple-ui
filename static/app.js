(function () {
  var inflight = false;
  var pollMs = 10000;
  var fastPollMs = 1000;
  var failCount = 0;
  var currentPresets = "";
  var lastRemainingSeconds = 0;
  var lastBlockingEnabled = true;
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
    lastBlockingEnabled = Boolean(data.blocking_enabled);
    setText("blocking-enabled", lastBlockingEnabled ? "Enabled" : "Disabled");
    byId("blocking-enabled").className = "status-pill " + (lastBlockingEnabled ? "status-ok" : "status-bad");
    lastRemainingSeconds = Number(data.remaining_disable_seconds || 0);
    setText("remaining", formatRemaining(lastRemainingSeconds));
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
    return api("/api/status", { method: "GET" }).then(function (body) {
      failCount = 0;
      renderStatus(body.data);
    }).catch(function (err) {
      failCount += 1;
      setMessage("err", "Status refresh failed: " + err.message);
    });
  }

  function disable(minutes) {
    inflight = true;
    clearMessage();
    return api("/api/blocking/disable", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ minutes: Number(minutes) })
    }).then(function (body) {
      renderStatus(body.data.status);
      setMessage("ok", "Blocking disabled for " + body.data.requested_minutes + " minute(s).");
    }).catch(function (err) {
      setMessage("err", "Disable failed: " + err.message);
    }).finally(function () { inflight = false; });
  }

  function restore() {
    inflight = true;
    clearMessage();
    return api("/api/blocking/restore", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{}"
    }).then(function (body) {
      renderStatus(body.data.status);
      setMessage("ok", "Blocking restored.");
    }).catch(function (err) {
      setMessage("err", "Restore failed: " + err.message);
    }).finally(function () { inflight = false; });
  }

  byId("custom-form").addEventListener("submit", function (e) {
    e.preventDefault();
    var val = Number(byId("custom-minutes").value);
    disable(val);
  });

  byId("restore-btn").addEventListener("click", function () { restore(); });

  function schedule() {
    var shouldFastPoll = !lastBlockingEnabled && lastRemainingSeconds <= 60;
    var basePollMs = shouldFastPoll ? fastPollMs : pollMs;
    setTimeout(function () {
      loadStatus().finally(schedule);
    }, basePollMs);
  }

  loadStatus().finally(schedule);
})();
