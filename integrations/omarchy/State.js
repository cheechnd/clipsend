.pragma library

// Only a standalone web address gets an action. Keep the original text for Copy.
function webLink(text) {
  var value = String(text || "").trim()
  if (!/^https?:\/\/[^/?#]/i.test(value) || /[\s\x00-\x1f\x7f\\<>"]/.test(value)) return ""
  try {
    var url = new URL(value)
    return url.hostname && !url.username && !url.password ? value : ""
  } catch (error) {
    return ""
  }
}

// Convert the entire drop or reject it. A mixed local/remote selection must
// never send only the files that happened to be understood.
function droppedFilePaths(urls) {
  if (!urls || !urls.length || urls.length > 16) return []
  var paths = []
  for (var i = 0; i < urls.length; i++) {
    var url = String(urls[i])
    if (url.indexOf("file:///") !== 0) return []
    try {
      var path = decodeURIComponent(url.slice(7))
      if (path.indexOf("\0") >= 0) return []
      paths.push(path)
    } catch (error) {
      return []
    }
  }
  return paths
}

function copyObject(value) {
  var out = {}
  for (var key in value || {}) out[key] = value[key]
  return out
}

function settleAction(state, event) {
  var next = copyObject(state)
  var actions = copyObject(state.requestActions)
  next.action = actions[event.id] || ""
  delete actions[event.id]
  next.requestActions = actions
  next.effects = []
  return next
}

function chooseDevice(state) {
  var devices = Array.isArray(state.devices) ? state.devices : []
  var selected = String(state.selectedAlias || "")
  for (var i = 0; i < devices.length; i++)
    if (String(devices[i].alias || "") === selected) return selected
  return devices.length ? String(devices[0].alias || "") : ""
}

function reduce(state, event) {
  var next = copyObject(state)
  next.effects = []
  if (!event || event.version !== 1 || typeof event.type !== "string") return next

  if (event.type === "devices") {
    next.devices = Array.isArray(event.devices) ? event.devices : []
    next.selectedAlias = chooseDevice(next)
  } else if (event.type === "inbox") {
    next.inbox = Array.isArray(event.items) ? event.items : []
  } else if (event.type === "incoming") {
    next.noticeKind = event.clipboard === "copied" ? "success" : "info"
    next.noticeAction = ""
    next.notice = "Received from " + String(event.alias || "device")
    if (event.clipboard === "copied") next.notice += " · Copied to clipboard"
    if (event.clipboard === "failed") next.notice += " · Copy failed"
    next.effects = ["inbox"]
  } else if (event.type === "pairing") {
    if (!state.pairCancelling)
      next.pairing = { qr: String(event.qr || ""), png: String(event.png || ""), expiresAt: event.expiresAt }
  } else if (event.type === "approval") {
    next.approval = { requestId: String(event.requestId || event.id || ""), name: String(event.name || "Device") }
  } else if (event.type === "status" || event.type === "progress") {
    if (event.type === "progress" && Number(event.total) > 0) {
      next.notice = "Sending " + Math.floor(Number(event.bytes) * 100 / Number(event.total)) + "%"
    } else if (event.state === "preparing") next.notice = "Preparing…"
    else if (event.state === "waiting") next.notice = "Waiting for device…"
    else if (event.state === "sending") next.notice = "Sending…"
    else if (event.state === "receive_restored") {
      next.receiving = true
      next.receiveEndpoint = String(event.endpoint || next.receiveEndpoint || "")
      next.notice = "Receiving is on"
    }
    if (next.notice !== state.notice) next.noticeKind = "info"
  } else if (event.type === "result") {
    next = settleAction(state, event)
    if (["send", "receive", "pair", "rename", "unpair", "copy", "save", "open", "clear", "approve"].indexOf(next.action) >= 0) {
      next.noticeKind = "success"
      next.noticeAction = next.action
    }
    if (next.action === "devices") {
      next.devices = Array.isArray(event.devices) ? event.devices : []
      next.selectedAlias = chooseDevice(next)
      if (next.notice === "Starting ClipSend…") next.notice = "Connected"
    } else if (next.action === "inbox") {
      next.inbox = Array.isArray(event.items) ? event.items : []
    } else if (next.action === "receive") {
      next.receiving = event.enabled === true
      next.receiveEndpoint = next.receiving ? String(event.endpoint || "") : ""
      next.notice = next.receiving ? "Receiving is on" : "Receiving is off"
    } else if (next.action === "send") {
      next.notice = event.state === "received" ? "Sent" : String(event.state || "Transfer complete")
      if (event.id === state.activeRequest) {
        next.activeRequest = ""
        next.activePayload = null
        next.failedSend = null
      }
    } else if (next.action === "pair") {
      next.pairing = null
      next.pairRequest = ""
      next.pairCancelling = false
      next.notice = "Device paired"
      next.effects = ["devices", "inbox"]
    } else if (next.action === "rename" || next.action === "unpair") {
      next.notice = next.action === "rename" ? "Device renamed" : "Device unpaired"
      if (next.action === "rename") next.effects = ["devices"]
    } else if (next.action === "clear") {
      next.notice = "Cleared"
      next.effects = ["inbox"]
    } else if (next.action === "copy") {
      next.notice = ""
    } else if (next.action === "open") {
      next.notice = "Opened"
    } else if (next.action === "save") {
      next.notice = "Saved"
    } else if (next.action === "approve") {
      next.notice = ""
      next.approval = null
    }
  } else if (event.type === "error") {
    next = settleAction(state, event)
    next.noticeKind = "error"
    next.noticeAction = next.action
    next.notice = String(event.message || event.code || "Action failed")
    if (event.code === "cancelled") {
      next.noticeKind = "info"
      next.notice = next.action === "pair" ? "Pairing cancelled" : "Cancelled"
    }
    if (event.id === state.activeRequest) {
      next.activeRequest = ""
      next.failedSend = event.code === "cancelled" ? null : state.activePayload
      if (next.failedSend) next.failedSend = Object.assign({}, next.failedSend, { code: String(event.code || "") })
      next.activePayload = null
    }
    if (next.action === "clear") next.effects = ["inbox"]
    if (next.action === "pair") { next.pairing = null; next.pairRequest = ""; next.pairCancelling = false }
  }
  return next
}
