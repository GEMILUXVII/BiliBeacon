"use strict"

const $ = id => document.getElementById(id)
const features = {live_start:"开播提醒", live_end:"下播提醒", live_report:"直播报告", dynamic:"动态推送", at_all:"@全体成员"}
const adapters = {qqofficial:"QQ 官方机器人", onebot:"OneBot", webhook:"Webhook"}
const labels = {group:"群聊", private:"私聊"}
let key = "", revision = "", adapter = "", saved = [], draft = [], selected = null, original = new Map()
let rooms = new Map(), timer, saving = false

function element(tag, text, style) {
  const node = document.createElement(tag)
  if (text !== undefined) node.textContent = text
  if (style) node.className = style
  return node
}
function message(text, error = false) {
  $("message").textContent = text
  $("message").className = error ? "error" : $("review").disabled ? "" : "dirty"
}
async function api(path, data) {
  const options = {headers:{"X-API-Key":key}, cache:"no-store", redirect:"error"}
  if (data) {
    options.method = "PUT"
    options.headers["Content-Type"] = "application/json"
    options.body = JSON.stringify(data)
  }
  const response = await fetch("/api/" + path, options)
  const json = await response.json()
  if (!response.ok) throw new Error(json.message || "请求失败，请重试")
  return json.data
}
function changed(item) {
  return JSON.stringify(original.get(item.uid)) !== JSON.stringify(item)
}
function diff() {
  const ids = new Set(draft.map(item => item.uid))
  return [
    ...draft.filter(changed).map(item => ({item, old:original.get(item.uid)})),
    ...saved.filter(item => !ids.has(item.uid)).map(old => ({old}))
  ]
}
function label(item) { return item.name.trim() || (item.uid ? "UID " + item.uid : "新主播") }
function updateBar() {
  const count = diff().length
  $("review").disabled = !count
  $("undo").textContent = count ? "放弃更改" : "重新加载"
  message(count ? count + " 项更改尚未保存" : "已与配置文件同步")
  $("summary").textContent = draft.length + " 位主播 · " + draft.filter(i => i.features.dynamic).length + " 个动态订阅"
}
function list() {
  const query = $("search").value.toLowerCase().trim()
  $("list").replaceChildren()
  for (const [index,item] of draft.entries()) {
    if (item !== selected && !(item.name + " " + item.uid).toLowerCase().includes(query)) continue
    const button = element("button", undefined, "person")
    const info = element("span")
    info.append(element("b",label(item)),element("small",item.uid ? "UID " + item.uid : "等待填写 UID"))
    button.setAttribute("aria-pressed", String(item === selected))
    const number = element("span", String(index+1).padStart(2, "0"), "index")
    number.setAttribute("aria-hidden", "true")
    button.append(number,info)
    if (changed(item)) button.append(element("span",undefined,"pending"))
    button.onclick = () => { selected = item; render() }
    $("list").append(button)
  }
  if (!$("list").childElementCount) $("list").append(element("p",query ? "没有匹配的主播" : "还没有订阅"))
}
function onEdit() { list(); updateBar(); showStatus() }
function showStatus() {
  if (!selected) return
  const room = rooms.get(selected.uid)
  const f = selected.features
  $("live").className = ""
  if (!original.has(selected.uid)) $("live").textContent = "待添加"
  else if (!f.live_start && !f.live_end && !f.live_report) $("live").textContent = f.dynamic ? "仅动态" : "通知已关闭"
  else if (!room?.connected) $("live").textContent = "直播未连接"
  else if (room.is_live) {
    $("live").textContent = "直播中"
    $("live").classList.add("on")
  } else $("live").textContent = "未开播"
}
async function status() {
  const current = key
  try {
    const [data, info] = await Promise.all([api("rooms"), api("status")])
    if (!current || key !== current) return
    rooms = new Map(data.map(r => [String(r.uid),r]))
    $("version").textContent = info.version
    showStatus()
  } catch {
    if (current === key) {
      $("version").textContent = "状态不可用"
      $("live").textContent = "状态未知"
    }
  }
}

function emptyTarget() {
  return adapter === "qqofficial" ? {type:"group", group_openid:""} : {type:"group", id:""}
}
function targets() {
  const official = adapter === "qqofficial"
  $("targets").replaceChildren()
  selected.targets.forEach((target, index) => {
    const row = element("div",undefined,"target")
    if (!official) {
      const type = element("select")
      type.setAttribute("aria-label","目标类型 " + (index+1))
      for (const [value, text] of Object.entries(labels)) type.add(new Option(text,value))
      type.value = target.type
      type.onchange = () => { target.type = type.value; targets(); onEdit() }
      row.append(type)
    }
    const input = element("input")
    const field = official ? "group_openid" : "id"
    input.placeholder = official ? "群 OpenID" : target.type === "group" ? "QQ 群号" : "QQ 号"
    input.setAttribute("aria-label", input.placeholder + " " + (index+1))
    input.value = target[field] || ""
    if (!official) input.inputMode = "numeric"
    input.oninput = () => { target[field] = input.value.trim(); onEdit() }
    const remove = element("button","×")
    remove.setAttribute("aria-label","移除目标 " + (index+1))
    remove.onclick = () => { selected.targets.splice(index,1); targets(); onEdit() }
    row.append(input,remove)
    $("targets").append(row)
  })
  $("hint").textContent = official ? "使用 -qq-group-id 获取当前机器人对应的群 OpenID。" : ""
}
function render() {
  $("blank").hidden = Boolean(selected)
  $("editor").hidden = !selected
  onEdit()
  if (!selected) {
    $("blank").querySelector("h2").textContent = $("search").value.trim() ? "没有匹配的主播" : "暂无订阅"
    return
  }
  $("uid").value = selected.uid
  $("uid").disabled = saved.some(item => item.uid === selected.uid) && !newItems.has(selected)
  $("name").value = selected.name
  $("adapter").textContent = adapters[adapter]
  $("features").replaceChildren()
  for (const [id,text] of Object.entries(features)) {
    const control = element("label",text,"choice")
    const input = element("input")
    input.type = "checkbox"
    input.checked = selected.features[id]
    input.onchange = () => { selected.features[id] = input.checked; onEdit() }
    control.prepend(input)
    $("features").append(control)
  }
  targets()
}
const newItems = new WeakSet()
function load(data) {
  const uid = selected?.uid
  revision = data.revision
  adapter = data.push_type
  saved = data.subscriptions
  original = new Map(saved.map(item => [item.uid,item]))
  draft = JSON.parse(JSON.stringify(saved))
  selected = draft.find(i => i.uid === uid) || draft[0]
  $("search").value = ""
  render()
  status()
}
function revealKey(visible) {
  $("key").type = visible ? "text" : "password"
  const title = visible ? "隐藏密钥" : "显示密钥"
  $("reveal").title = title
  $("reveal").setAttribute("aria-label",title)
}
$("reveal").onclick = () => revealKey($("key").type === "password")
$("unlock").onsubmit = async e => {
  e.preventDefault()
  const button = $("unlock").querySelector("button[type=submit]")
  if (button.disabled) return
  revealKey(false)
  button.disabled = true
  $("gateError").textContent = ""
  key = $("key").value
  try {
    load(await api("subscriptions"))
    $("key").value = ""
    $("gate").hidden = true
    document.body.classList.remove("locked")
    $("desk").hidden = $("session").hidden = $("heading").hidden = false
    timer = setInterval(status,30000)
  } catch (err) {
    key = ""
    $("gateError").textContent = err.message
  } finally { button.disabled = false }
}
$("lock").onclick = () => {
  if (saving) return
  if (diff().length && !confirm("放弃未保存的更改并锁定？")) return
  key = ""
  clearInterval(timer)
  saved = draft = []
  location.reload()
}
$("search").oninput = () => {
  const q = $("search").value.trim().toLowerCase()
  if (q && !(selected?.name + " " + selected?.uid).toLowerCase().includes(q)) {
    selected = draft.find(i => (i.name + " " + i.uid).toLowerCase().includes(q))
  } else if (!q && !selected) selected = draft[0]
  render()
}
$("add").onclick = () => {
  $("search").value = ""
  selected = {uid:"",name:"",targets:[emptyTarget()],features:{live_start:true,live_end:true,live_report:true,dynamic:true,at_all:false}}
  newItems.add(selected)
  draft.unshift(selected)
  render()
  $("list").scrollTop = 0
  $("uid").focus()
}
$("name").oninput = e => { selected.name = e.target.value; onEdit() }
$("uid").oninput = e => { selected.uid = e.target.value.trim(); onEdit() }
$("addTarget").onclick = () => {
  selected.targets.push(emptyTarget())
  targets()
  onEdit()
  $("targets").lastChild.querySelector("input").focus()
}
$("remove").onclick = () => {
  const index = draft.indexOf(selected)
  draft.splice(index,1)
  selected = draft[index] || draft.at(-1)
  $("search").value = ""
  render()
}
$("undo").onclick = async () => {
  if (diff().length) {
    if (confirm("放弃全部未保存的更改？")) load({revision,push_type:adapter,subscriptions:saved})
  } else {
    $("desk").inert = true
    try { load(await api("subscriptions")) }
    catch (err) { message(err.message,true) }
    finally { $("desk").inert = false }
  }
}

function invalid(item,reason) {
  selected = item
  $("search").value = ""
  render()
  message(reason,true)
  $("message").scrollIntoView({block:"nearest"})
}
function describe(item) {
  const notifications = Object.keys(features).filter(k=>item.features[k]).map(k=>features[k]).join("、")
  const recipients = item.targets.map(t => t.group_openid || labels[t.type]+" "+t.id).join("、")
  return (notifications || "通知已关闭") + " → " + recipients
}
$("review").onclick = () => {
  const ids = new Set()
  for (const item of draft) {
    if (!/^[1-9][0-9]*$/.test(item.uid) || ids.has(item.uid)) return invalid(item,"请填写有效且不重复的 UID")
    ids.add(item.uid)
    const targets = new Set()
    if (!item.targets.length) return invalid(item,"请至少添加一个推送目标")
    for (const target of item.targets) {
      const openID = target.group_openid || ""
      if (adapter === "qqofficial" ? (!/^[A-Za-z0-9_-]+$/.test(openID) || /^[0-9]+$/.test(openID)) : !/^[1-9][0-9]*$/.test(target.id || "")) {
        return invalid(item,adapter==="qqofficial" ? "请填写群 OpenID，不能使用数字群号" : "请输入有效的 QQ 号或群号")
      }
      const id = target.type + "/" + (openID || target.id)
      if (targets.has(id)) return invalid(item,"同一主播的推送目标不能重复")
      targets.add(id)
    }
  }
  $("changes").replaceChildren()
  for (const {item,old} of diff()) {
    const row = element("div")
    const action = !old ? "添加" : !item ? "移除" : "更新"
    const current = item || old
    row.append(element("b",action+" · "+label(current)+"  ("+current.uid+")"))
    if (old) row.append(element("p","原有 · "+label(old)+" · "+describe(old)))
    if (item) row.append(element("p","保存后 · "+describe(item)))
    $("changes").append(row)
  }
  $("saveError").textContent = ""
  $("layout").hidden = true
  $("confirm").hidden = false
  $("reviewTitle").focus({preventScroll:true})
  window.scrollTo(0,0)
}
function closeReview() {
  $("confirm").hidden = true
  $("layout").hidden = false
  $("review").focus()
}
$("back").onclick = closeReview
document.addEventListener("keydown", e => {
  if (e.key === "Escape" && !$("confirm").hidden && !saving) closeReview()
})
$("save").onclick = async () => {
  saving = $("save").disabled = $("back").disabled = $("lock").disabled = true
  try {
    load(await api("subscriptions",{revision, subscriptions:draft}))
    closeReview()
    message("订阅已保存，上一份配置已备份")
    $("message").scrollIntoView({block:"nearest"})
  } catch (err) { $("saveError").textContent = err.message }
  finally { saving = $("save").disabled = $("back").disabled = $("lock").disabled = false }
}
window.addEventListener("beforeunload",e => {
  if (diff().length) { e.preventDefault(); e.returnValue = true }
})
