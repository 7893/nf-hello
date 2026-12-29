/* ==========================================================================
   SubLedger v2.0.0 — Application Logic
   Clean 3-page SPA (Overview / Subscriptions / Wallets), 0ms Skin Engine,
   Right Slide-Over Drawers with Inline 2-Click Delete, Zero External Deps.
   ========================================================================== */

(function () {
  "use strict";

  const SKINS = [
    { id: "01", group: "极简网格", short: "01 瑞士扁平", name: "瑞士极简扁平", defaultMode: "light", swatches: ["#ffffff", "#f6f6f7", "#111214"] },
    { id: "02", group: "极简网格", short: "02 无框留白", name: "无框留白极简", defaultMode: "light", swatches: ["#ffffff", "#fafafa", "#0284c7"] },
    { id: "03", group: "质感与硬件", short: "03 柔和卡片", name: "Apple Bento 卡片", defaultMode: "light", swatches: ["#f5f5f7", "#ffffff", "#0071e3"] },
    { id: "04", group: "质感与硬件", short: "04 工业仪表", name: "工业硬件 OP-05", defaultMode: "light", swatches: ["#e8e8e2", "#141614", "#ff4d00"] },
    { id: "05", group: "质感与硬件", short: "05 暖纸手账", name: "日系暖纸手账", defaultMode: "light", swatches: ["#ede7da", "#fbf8f1", "#b84a39"] },
    { id: "08", group: "质感与硬件", short: "08 霜白玻璃", name: "霜白毛玻璃", defaultMode: "light", swatches: ["#edf1f5", "#ffffff", "#0071e3"] },
    { id: "06", group: "暗色与极客", short: "06 硬核终端", name: "硬核终端 TUI", defaultMode: "dark",  swatches: ["#080c09", "#101912", "#38f288"] },
    { id: "09", group: "暗色与极客", short: "09 深空极客", name: "Linear 深空极客", defaultMode: "dark", swatches: ["#090a0c", "#14161b", "#4f6ef7"] },
    { id: "07", group: "经典与个性", short: "07 新粗野",   name: "新粗野主义",   defaultMode: "light", swatches: ["#fffdf4", "#ffe500", "#111111"] },
    { id: "10", group: "经典与个性", short: "10 复古桌面", name: "复古 90s 桌面", defaultMode: "light", swatches: ["#008080", "#c0c0c0", "#000080"] },
    { id: "11", group: "经典与个性", short: "11 现代金融", name: "现代金融控制台", defaultMode: "light", swatches: ["#f6f9fc", "#ffffff", "#1e3a5f"] }
  ];

  const ICO_EXT = `<svg class="ui-ico" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M7 17 17 7"/><path d="M7 7h10v10"/></svg>`;
  const ICO_CHEV = `<svg class="ui-ico" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 18 6-6-6-6"/></svg>`;
  const ICO_CHECK = `<svg class="ui-ico" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>`;

  const CAT_LBL = {
    ai: "AI",
    gpu: "GPU / 算力",
    cloud: "云平台",
    vps: "VPS",
    domain: "域名",
    media: "影音",
    member: "会员",
    other: "其他"
  };

  const CYCLE_LBL = {
    monthly: "月",
    quarterly: "季",
    yearly: "年",
    one_time: "买断",
    free: "免费"
  };

  const CUR_SYM = {
    USD: "$",
    CNY: "¥",
    RMB: "¥",
    EUR: "€",
    GBP: "£",
    HKD: "HK$",
    JPY: "¥"
  };

  const state = {
    page: "overview",
    skin: document.documentElement.dataset.skin || "01",
    mode: document.documentElement.dataset.mode || "light",
    subs: [],
    bals: [],
    subSummary: {},
    balSummary: {},
    subStatus: "active",
    subCat: "all",
    subSort: "due",
    subQuery: "",
    balScope: "all",
    balCat: "all",
    balQuery: "",
    delTimers: { sub: null, bal: null }
  };

  const $ = id => document.getElementById(id);

  // --- Security & Formatting Helpers ---
  function esc(s) {
    return String(s ?? "").replace(/[&<>"']/g, m => ({
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;"
    }[m]));
  }

  function safeUrl(u) {
    const s = String(u || "").trim();
    return /^https?:\/\//i.test(s) ? s : "";
  }

  function fmtMoney(n, digits = 2) {
    const v = Number(n || 0);
    return Number.isFinite(v) ? v.toFixed(digits) : "0.00";
  }

  function fmtRelativeTime(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return String(iso);
    const diff = Math.max(0, Math.floor((Date.now() - d.getTime()) / 1000));
    if (diff < 60) return "刚刚";
    if (diff < 3600) return Math.floor(diff / 60) + " 分钟前";
    if (diff < 86400) return Math.floor(diff / 3600) + " 小时前";
    const p = x => String(x).padStart(2, "0");
    return `${d.getMonth() + 1}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
  }

  function toast(msg) {
    const el = $("toast");
    el.textContent = msg;
    el.classList.add("show");
    clearTimeout(el._t);
    el._t = setTimeout(() => el.classList.remove("show"), 2400);
  }

  function getPass() {
    try { return localStorage.getItem("subledger_pass") || ""; }
    catch { return ""; }
  }

  // --- Skin & Mode Engine (0ms Switch, Zero Reload) ---
  function getSkinMeta(id) {
    return SKINS.find(s => s.id === id) || SKINS[0];
  }

  function renderSkinMenu() {
    const cur = getSkinMeta(state.skin);
    $("skinLbl").textContent = cur.short;
    $("skinDot").style.background = cur.swatches[2];

    const groups = [];
    const byGroup = new Map();
    for (const s of SKINS) {
      if (!byGroup.has(s.group)) {
        byGroup.set(s.group, []);
        groups.push(s.group);
      }
      byGroup.get(s.group).push(s);
    }

    $("skinList").innerHTML = groups.map(grp => {
      const itemsHtml = byGroup.get(grp).map(s => {
        const active = s.id === cur.id;
        const dots = s.swatches.map(c => `<i style="background:${esc(c)}"></i>`).join("");
        return `<button type="button" class="skin-item${active ? " active" : ""}" data-skin-id="${s.id}" role="menuitem">
          <span class="skin-swatches" aria-hidden="true">${dots}</span>
          <span class="skin-id">${s.id}</span>
          <span class="skin-name">${esc(s.name)}</span>
          <span class="skin-check">${active ? ICO_CHECK : ""}</span>
        </button>`;
      }).join("");
      return `<div class="skin-group-label">${esc(grp)}</div>${itemsHtml}`;
    }).join("");
  }

  function applySkin(id, opts = {}) {
    const meta = getSkinMeta(id);
    state.skin = meta.id;
    document.documentElement.dataset.skin = meta.id;

    if (opts.useNaturalMode !== false) {
      state.mode = meta.defaultMode;
      document.documentElement.dataset.mode = state.mode;
    }

    try {
      localStorage.setItem("subledger_skin", state.skin);
      localStorage.setItem("subledger_mode", state.mode);
    } catch {}
    document.cookie = `subledger_style=${encodeURIComponent(state.skin)}; path=/; max-age=31536000; SameSite=Lax`;

    // Sync URL query silently if ?style= was present
    try {
      const u = new URL(location.href);
      if (u.searchParams.has("style")) {
        u.searchParams.set("style", state.skin);
        history.replaceState(null, "", u.pathname + u.search + u.hash);
      }
    } catch {}

    renderSkinMenu();
    closeSkinMenu();
    if (opts.notify) toast(`已切换皮肤：${meta.short}`);
  }

  function stepSkin(delta) {
    const idx = SKINS.findIndex(s => s.id === state.skin);
    const nextIdx = (idx + delta + SKINS.length) % SKINS.length;
    applySkin(SKINS[nextIdx].id, { useNaturalMode: true, notify: true });
  }

  function toggleMode() {
    state.mode = state.mode === "dark" ? "light" : "dark";
    document.documentElement.dataset.mode = state.mode;
    try { localStorage.setItem("subledger_mode", state.mode); } catch {}
    toast(state.mode === "dark" ? "已切换深色模式" : "已切换浅色模式");
  }

  function toggleSkinMenu(force) {
    const wrap = $("skinWrap");
    const open = typeof force === "boolean" ? force : !wrap.classList.contains("open");
    wrap.classList.toggle("open", open);
    $("skinBtn").setAttribute("aria-expanded", String(open));
  }

  function closeSkinMenu() {
    toggleSkinMenu(false);
  }

  // --- Navigation ---
  function switchPage(page) {
    if (!["overview", "subs", "wallets"].includes(page)) return;
    state.page = page;
    document.querySelectorAll(".nav-tab[data-page]").forEach(btn => {
      const active = btn.dataset.page === page;
      btn.classList.toggle("active", active);
      btn.setAttribute("aria-selected", String(active));
    });
    document.querySelectorAll(".page").forEach(sec => {
      sec.classList.toggle("active", sec.id === "page-" + page);
    });
    $("primaryAddBtn").textContent = page === "wallets" ? "+ 新增钱包" : "+ 新增订阅";
  }

  function focusSearch() {
    if (state.page === "overview") switchPage("subs");
    const target = state.page === "wallets" ? $("balSearch") : $("subSearch");
    if (target) {
      target.focus();
      target.select();
    }
  }

  function openPrimaryCreate() {
    if (state.page === "wallets") openBalDrawer(null);
    else openSubDrawer(null);
  }

  // --- Auth Modal ---
  function updateAuthUI() {
    const req = !!(state.subSummary.auth_required || state.balSummary.auth_required);
    const btn = $("authBtn");
    btn.style.display = req ? "inline-flex" : "none";
    $("authTxt").textContent = getPass() ? "已解锁" : "口令";
  }

  function openAuthModal() {
    $("authInput").value = getPass();
    $("authMask").classList.add("open");
    $("authMask").setAttribute("aria-hidden", "false");
    setTimeout(() => $("authInput").focus(), 30);
  }

  function closeAuthModal() {
    $("authMask").classList.remove("open");
    $("authMask").setAttribute("aria-hidden", "true");
  }

  // --- Rendering: Header Badges & Overview ---
  function hasPositiveBalance(b) {
    return b.balance !== null && b.balance !== undefined && Number(b.balance) > 0;
  }

  function isActiveWallet(b) {
    if (hasPositiveBalance(b)) return true;
    if (b.granted_balance !== null && b.granted_balance !== undefined && Number(b.granted_balance) > 0) return true;
    if (b.source === "api" && b.status === "ok" && (b.balance === null || b.balance === undefined)) return true;
    return false;
  }

  function getFundedAccounts(list) {
    return (list || []).filter(hasPositiveBalance);
  }

  function renderNavCounts() {
    const activeSubs = state.subSummary.active_count ?? state.subs.filter(x => x.status !== "inactive").length;
    const fundedCount = getFundedAccounts(state.bals).length;
    $("navSubCnt").textContent = activeSubs;
    $("navWalCnt").textContent = fundedCount;
  }

  function renderOverview() {
    const s = state.subSummary || {};
    const b = state.balSummary || {};
    const funded = getFundedAccounts(state.bals);
    const fundedFiatCount = (state.bals || []).filter(x =>
      x.balance !== null && x.balance !== undefined && Number(x.balance) > 0 && (x.currency || "").toUpperCase() !== "CU"
    ).length;

    // KPI 1: Auto-renew monthly
    $("kpiAutoUsd").textContent = "$" + fmtMoney(s.auto_renew_monthly_usd || 0);
    $("kpiAutoSub").textContent = `≈ ¥${fmtMoney(s.auto_renew_cny_est || 0)}/月 · ${s.auto_renew_count || 0} 项自动扣费`;

    // KPI 2: Active monthly avg
    $("kpiActiveUsd").textContent = "$" + fmtMoney(s.monthly_usd || 0);
    $("kpiActiveSub").textContent = `年化 $${fmtMoney(s.yearly_usd || 0, 0)} · ${s.active_count || 0} 项生效`;

    // KPI 3: Cash balance total
    $("kpiBalUsd").textContent = "$" + fmtMoney(b.total_usd || 0);
    $("kpiBalSub").textContent = `≈ ¥${fmtMoney(b.total_cny_est || 0)} · ${fundedFiatCount} 个有余额账户`;

    // KPI 4: Compute Units (CU) or fallback to Nearest Renewal
    const cuItems = state.bals.filter(x => (x.currency || "").toUpperCase() === "CU" && x.balance !== null && x.balance !== undefined);
    const cuCard = $("kpiCuCard");
    if (cuItems.length > 0) {
      const totalCu = cuItems.reduce((acc, it) => acc + Number(it.balance || 0), 0);
      const firstCu = cuItems[0];
      cuCard.classList.add("is-cu");
      cuCard.dataset.target = "wallets";
      $("kpiCuLabel").textContent = "算力资源 (CU)";
      $("kpiCuVal").innerHTML = `${esc(fmtMoney(totalCu))}<span class="kpi-unit">CU</span>`;
      $("kpiCuSub").textContent = cuItems.length === 1
        ? `${firstCu.display_name}${firstCu.detail ? " · " + firstCu.detail : " · 独立算力单元"}`
        : `${cuItems.length} 个算力账户 · 独立算力单元`;
    } else {
      cuCard.classList.remove("is-cu");
      cuCard.dataset.target = "subs";
      $("kpiCuLabel").textContent = "最近续费";
      const upcoming = state.subs
        .filter(x => x.status !== "inactive" && (x.effective_due_date || x.next_due_date) && x.days_left !== null)
        .sort((x, y) => x.days_left - y.days_left);
      if (upcoming.length > 0) {
        const f = upcoming[0];
        const due = f.effective_due_date || f.next_due_date;
        const lbl = f.days_left < 0
          ? `已逾期 ${Math.abs(f.days_left)} 天`
          : (f.days_left === 0 ? "今日到期" : `剩 ${f.days_left} 天`);
        $("kpiCuVal").textContent = f.name;
        $("kpiCuSub").textContent = `${due} · ${lbl}`;
      } else {
        $("kpiCuVal").textContent = "暂无待续费";
        $("kpiCuSub").textContent = "全部订阅状态良好";
      }
    }

    // Left Panel: Upcoming Timeline (up to 6 active subs sorted by nearest days_left)
    const activeSubs = state.subs
      .filter(x => x.status !== "inactive")
      .sort((a, b) => {
        const da = a.days_left === null || a.days_left === undefined ? 999999 : a.days_left;
        const db = b.days_left === null || b.days_left === undefined ? 999999 : b.days_left;
        return da - db || a.id - b.id;
      })
      .slice(0, 6);

    const tlEl = $("ovTimelineList");
    if (!activeSubs.length) {
      tlEl.innerHTML = `<div class="empty-state compact">暂无生效中的订阅项目</div>`;
    } else {
      tlEl.innerHTML = activeSubs.map(it => {
        const due = it.effective_due_date || it.next_due_date;
        const d = it.days_left;
        let badgeCls = "";
        let badgeMain = "长期有效";
        let badgeDate = "";
        if (due && d !== null && d !== undefined) {
          if (d < 0) { badgeCls = " is-urgent"; badgeMain = `逾期 ${Math.abs(d)} 天`; }
          else if (d === 0) { badgeCls = " is-urgent"; badgeMain = "今日到期"; }
          else if (d <= 3) { badgeCls = " is-urgent"; badgeMain = `剩 ${d} 天`; }
          else if (d <= 7) { badgeCls = " is-soon"; badgeMain = `剩 ${d} 天`; }
          else { badgeMain = `剩 ${d} 天`; }
          badgeDate = due.slice(5);
        }

        const metaParts = [it.region, it.payment_method, it.plan_tier].filter(Boolean);
        const subtitle = metaParts.length ? metaParts.join(" · ") : (CAT_LBL[it.category] || it.category || "");

        const isBundleChild = it.price === 0 && !!it.bundle_group;
        const isFree = !isBundleChild && (it.price === 0 || it.cycle === "free");
        const sym = CUR_SYM[(it.currency || "USD").toUpperCase()] || ((it.currency || "") + " ");
        let priceHtml = "";
        if (isBundleChild) {
          priceHtml = `<span class="tl-cyc">包含于主项</span>`;
        } else if (isFree) {
          priceHtml = `免费`;
        } else {
          const cyc = CYCLE_LBL[it.cycle] || it.cycle;
          priceHtml = `${esc(sym)}${fmtMoney(it.price)} <span class="tl-cyc">/${esc(cyc)}</span>`;
        }
        const stText = it.status === "auto_renew" ? "自动续费" : "有效期内";

        return `<div class="timeline-row" data-sub-id="${it.id}" role="button" tabindex="0">
          <div class="tl-badge${badgeCls}">
            <span class="tl-badge-main">${esc(badgeMain)}</span>
            ${badgeDate ? `<span class="tl-badge-date">${esc(badgeDate)}</span>` : ""}
          </div>
          <div class="tl-main">
            <div class="tl-name">${esc(it.name)}</div>
            <div class="tl-meta">${esc(subtitle)}</div>
          </div>
          <div class="tl-cost">
            <div class="tl-price">${priceHtml}</div>
            <div class="tl-status">${stText}</div>
          </div>
        </div>`;
      }).join("");
    }

    // Right Panel: Funded Accounts & Compute Units ONLY
    const walEl = $("ovWalletList");
    $("ovLastSync").textContent = "上次同步：" + fmtRelativeTime(b.last_checked_at);

    if (!funded.length) {
      walEl.innerHTML = `<div class="empty-state compact">暂无有余额账户或算力资源</div>`;
    } else {
      const totalUsd = Number(b.total_usd || 0);
      walEl.innerHTML = funded.map(it => {
        const cur = (it.currency || "USD").toUpperCase();
        const isCU = cur === "CU";
        const hasBal = it.balance !== null && it.balance !== undefined && Number(it.balance) > 0;
        const hasGrant = !hasBal && it.granted_balance !== null && it.granted_balance !== undefined && Number(it.granted_balance) > 0;
        const isPromo = !hasBal && !hasGrant;
        const sym = CUR_SYM[cur] || (cur + " ");

        let amtText = "";
        let bottomHtml = "";
        if (isCU) {
          amtText = `${fmtMoney(it.balance)} CU`;
          bottomHtml = `<span class="cu-tag">算力单元</span>
            ${it.detail ? `<span class="wm-detail">${esc(it.detail)}</span>` : ""}`;
        } else if (hasBal) {
          amtText = `${sym}${fmtMoney(it.balance)}`;
          const usdVal = Number(it.balance_usd || 0);
          const pct = totalUsd > 0 ? Math.max(3, Math.min(100, Math.round((usdVal / totalUsd) * 100))) : 0;
          const rightSub = cur !== "USD" && it.balance_usd !== null && it.balance_usd !== undefined
            ? `≈ $${fmtMoney(it.balance_usd)}`
            : `${pct}%`;
          bottomHtml = `<div class="mini-bar" aria-hidden="true"><span class="mini-bar-fill" style="width:${pct}%"></span></div>
            <span class="wm-sub">${esc(rightSub)}</span>`;
        } else if (hasGrant) {
          amtText = `${sym}${fmtMoney(it.granted_balance)} 配额`;
          bottomHtml = `<span class="cu-tag">免费配额</span>
            ${it.detail ? `<span class="wm-detail">${esc(it.detail)}</span>` : ""}`;
        } else {
          amtText = "赠金生效";
          bottomHtml = `<span class="cu-tag">活跃赠金</span>
            ${it.detail ? `<span class="wm-detail">${esc(it.detail)}</span>` : ""}`;
        }

        return `<div class="wallet-mini-row${isCU || hasGrant || isPromo ? " is-cu" : ""}" data-bal-id="${it.id}" role="button" tabindex="0">
          <div class="wm-top">
            <span class="wm-name">${esc(it.display_name)}</span>
            <span class="wm-amt">${esc(amtText)}</span>
          </div>
          <div class="wm-bottom">${bottomHtml}</div>
        </div>`;
      }).join("");
    }
  }

  // --- Rendering: Page 2 Subscriptions Ledger ---
  function renderSubs() {
    const q = state.subQuery.trim().toLowerCase();
    const list = state.subs.filter(it => {
      if (state.subStatus === "active") {
        if (it.status === "inactive") return false;
      } else if (state.subStatus !== "all") {
        if (it.status !== state.subStatus) return false;
      }

      if (state.subCat === "cloud_vps") {
        if (it.category !== "cloud" && it.category !== "vps") return false;
      } else if (state.subCat !== "all" && it.category !== state.subCat) {
        return false;
      }

      if (q) {
        const hay = [
          it.name, it.region, it.plan_tier, it.payment_method,
          it.bundle_group, it.note, CAT_LBL[it.category] || ""
        ].join(" ").toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    list.sort((a, b) => {
      if (state.subSort === "price_desc") return (b.monthly_usd || 0) - (a.monthly_usd || 0) || b.id - a.id;
      if (state.subSort === "newest") return b.id - a.id;
      const ia = a.status === "inactive" ? 1 : 0;
      const ib = b.status === "inactive" ? 1 : 0;
      if (ia !== ib) return ia - ib;
      const da = a.days_left === null || a.days_left === undefined ? 999999 : a.days_left;
      const db = b.days_left === null || b.days_left === undefined ? 999999 : b.days_left;
      return da - db || a.id - b.id;
    });

    const body = $("subLedgerBody");
    if (!list.length) {
      body.innerHTML = `<div class="empty-state">当前筛选条件下暂无订阅记录</div>`;
      return;
    }

    body.innerHTML = list.map(it => {
      const href = safeUrl(it.url);
      const extLink = href
        ? `<a class="ext-link" href="${esc(href)}" target="_blank" rel="noopener noreferrer" title="打开管理网址" aria-label="打开管理网址">${ICO_EXT}</a>`
        : "";

      const subParts = [];
      if (it.region) subParts.push(it.region);
      if (it.plan_tier) subParts.push(it.plan_tier);
      if (it.bundle_group) subParts.push("📦 " + it.bundle_group);
      if (!subParts.length) subParts.push(CAT_LBL[it.category] || it.category || "其他");
      const subLine = subParts.join(" · ");
      const subTitle = it.note ? `${subLine} — ${it.note}` : subLine;

      const dotCls = it.status === "auto_renew" ? "is-auto" : (it.status === "inactive" ? "is-off" : "is-exp");
      const stLabel = it.status === "auto_renew" ? "自动续费" : (it.status === "inactive" ? "已停订" : "有效期内");

      const due = it.effective_due_date || it.next_due_date;
      let dueMain = "";
      let dueCls = "";
      let dueSub = "";
      if (it.status === "inactive") {
        dueMain = "已停订";
        dueCls = "is-muted";
        dueSub = "已归档";
      } else if (!due) {
        dueMain = "长期有效";
        dueCls = "is-green";
        dueSub = "无到期日";
      } else {
        const d = it.days_left;
        if (d < 0) { dueMain = `已逾期 ${Math.abs(d)} 天`; dueCls = "is-red"; }
        else if (d === 0) { dueMain = "今日到期"; dueCls = "is-red"; }
        else if (d <= 3) { dueMain = `剩 ${d} 天`; dueCls = "is-red"; }
        else if (d <= 7) { dueMain = `剩 ${d} 天`; dueCls = "is-amber"; }
        else { dueMain = `剩 ${d} 天`; dueCls = ""; }
        dueSub = it.billing_day ? `${due} · 每月${it.billing_day}日` : due;
      }

      const isBundleChild = it.price === 0 && !!it.bundle_group;
      const isFree = !isBundleChild && (it.price === 0 || it.cycle === "free");
      const cur = (it.currency || "USD").toUpperCase();
      const sym = CUR_SYM[cur] || (cur + " ");
      let costMainHtml = "";
      let costSubHtml = "";
      if (isBundleChild) {
        costMainHtml = `<span class="is-bundle">打包含于主项</span>`;
      } else if (isFree) {
        costMainHtml = `<span class="is-free">免费</span>`;
      } else {
        const cyc = CYCLE_LBL[it.cycle] || it.cycle;
        costMainHtml = `${esc(sym)}${fmtMoney(it.price)} <span class="cost-cyc">/${esc(cyc)}</span>`;
        if (it.status === "inactive") {
          costSubHtml = `<div class="cost-sub">不计入月费</div>`;
        } else if ((it.cycle !== "monthly" || cur !== "USD") && it.monthly_usd > 0) {
          costSubHtml = `<div class="cost-sub">≈ $${fmtMoney(it.monthly_usd)}/月</div>`;
        }
      }

      return `<div class="ledger-row${it.status === "inactive" ? " is-inactive" : ""}" data-sub-id="${it.id}" role="button" tabindex="0">
        <div class="col-service">
          <div class="svc-title-line">
            <span class="svc-name">${esc(it.name)}</span>
            ${extLink}
          </div>
          <div class="svc-sub" title="${esc(subTitle)}">${esc(subLine)}</div>
        </div>
        <div class="col-pay">
          <div class="status-line">
            <span class="st-dot ${dotCls}" aria-hidden="true"></span>
            <span>${stLabel}</span>
          </div>
          ${it.payment_method ? `<div class="pay-sub">${esc(it.payment_method)}</div>` : ""}
        </div>
        <div class="col-due">
          <div class="due-main ${dueCls}">${esc(dueMain)}</div>
          <div class="due-sub">${esc(dueSub)}</div>
        </div>
        <div class="col-cost">
          <div class="cost-main">${costMainHtml}</div>
          ${costSubHtml}
        </div>
        <div class="col-chev" aria-hidden="true"><span class="row-chev">${ICO_CHEV}</span></div>
      </div>`;
    }).join("");
  }

  // --- Rendering: Page 3 Wallets & Compute ---
  function matchesBalCategory(b, filterCat) {
    if (filterCat === "all") return true;
    if (filterCat === "cloud") return b.category === "cloud" || b.category === "vps";
    if (filterCat === "other") return !["ai", "gpu", "cloud", "vps"].includes(b.category);
    return b.category === filterCat;
  }

  function renderWalletRow(b, isZero) {
    const href = safeUrl(b.console_url);
    const extLink = href
      ? `<a class="ext-link" href="${esc(href)}" target="_blank" rel="noopener noreferrer" title="打开控制台" aria-label="打开控制台">${ICO_EXT}</a>`
      : "";

    const cur = (b.currency || "USD").toUpperCase();
    const isCU = cur === "CU";
    const hasBal = hasPositiveBalance(b);
    const hasGrant = !hasBal && b.granted_balance !== null && b.granted_balance !== undefined && Number(b.granted_balance) > 0;
    const isPromo = !hasBal && !hasGrant && b.source === "api" && b.status === "ok" && (b.balance === null || b.balance === undefined);
    const isEmpty = b.balance === null || b.balance === undefined;
    const sym = CUR_SYM[cur] || (cur + " ");

    let srcCls = "is-manual";
    let srcTxt = "手动";
    if (b.source === "api" && b.status === "ok") { srcCls = "is-api"; srcTxt = "API 实时"; }
    else if (b.status === "unsupported") { srcCls = "is-warn"; srcTxt = "无余额 API"; }
    else if (b.status === "error") { srcCls = "is-err"; srcTxt = "同步异常"; }

    let amtMain = "";
    let amtCls = "";
    let amtSub = "";
    if (isCU) {
      amtMain = `${fmtMoney(b.balance)} CU`;
      amtCls = " is-cu";
      amtSub = "算力单元";
    } else if (hasBal) {
      amtMain = `${sym}${fmtMoney(b.balance)}`;
      if (cur !== "USD" && b.balance_usd !== null && b.balance_usd !== undefined) {
        amtSub = `≈ $${fmtMoney(b.balance_usd)}`;
      } else if (b.pending_charges !== null && b.pending_charges !== undefined && Number(b.pending_charges) > 0) {
        amtSub = `待付 $${fmtMoney(b.pending_charges)}`;
      } else if (b.granted_balance !== null && b.granted_balance !== undefined && Number(b.granted_balance) > 0 && Number(b.topped_up_balance || 0) === 0) {
        amtSub = "免费额度";
      }
    } else if (hasGrant) {
      amtMain = `${sym}${fmtMoney(b.granted_balance)}`;
      amtCls = " is-cu";
      amtSub = "免费配额";
    } else if (isPromo) {
      amtMain = "赠金生效中";
      amtCls = " is-promo";
      amtSub = "不计入现金";
    } else if (isEmpty) {
      amtMain = "待手填";
      amtCls = " is-muted";
      amtSub = b.status === "unsupported" ? "控制台查看" : "";
    } else {
      amtMain = `${sym}${fmtMoney(b.balance)}`;
      amtCls = " is-muted";
    }

    const detailText = b.detail || "";
    const catText = CAT_LBL[b.category] || b.category || "其他";

    return `<div class="ledger-row${isZero ? " is-zero" : ""}" data-bal-id="${b.id}" role="button" tabindex="0">
      <div class="col-service">
        <div class="svc-title-line">
          <span class="svc-name">${esc(b.display_name)}</span>
          ${extLink}
        </div>
        ${detailText ? `<div class="svc-sub" title="${esc(detailText)}">${esc(detailText)}</div>` : ""}
      </div>
      <div class="col-pay">
        <span class="w-cat">${esc(catText)}</span>
      </div>
      <div class="col-due">
        <span class="wc-src ${srcCls}"><i></i>${esc(srcTxt)}</span>
      </div>
      <div class="col-cost">
        <div class="cost-main${amtCls}">${esc(amtMain)}</div>
        ${amtSub ? `<div class="cost-sub">${esc(amtSub)}</div>` : ""}
      </div>
      <div class="col-chev" aria-hidden="true"><span class="row-chev">${ICO_CHEV}</span></div>
    </div>`;
  }

  function renderWallets() {
    const bSum = state.balSummary || {};
    const allBals = state.bals || [];

    // Update top 3-KPI strip
    const fiatFunded = allBals.filter(x => hasPositiveBalance(x) && (x.currency || "").toUpperCase() !== "CU");
    $("walKpiFiat").textContent = "$" + fmtMoney(bSum.total_usd || 0);
    $("walKpiFiatSub").textContent = `≈ ¥${fmtMoney(bSum.total_cny_est || 0)} · ${fiatFunded.length} 个有余额账户`;

    const cuItems = allBals.filter(x => (x.currency || "").toUpperCase() === "CU" && x.balance !== null && x.balance !== undefined);
    if (cuItems.length > 0) {
      const totalCu = cuItems.reduce((acc, it) => acc + Number(it.balance || 0), 0);
      $("walKpiCu").innerHTML = `${esc(fmtMoney(totalCu))}<span class="kpi-unit">CU</span>`;
      $("walKpiCuSub").textContent = cuItems.length === 1
        ? `${cuItems[0].display_name} · 独立算力单元`
        : `${cuItems.length} 个算力账户 · 独立算力单元`;
    } else {
      $("walKpiCu").textContent = "—";
      $("walKpiCuSub").textContent = "暂无算力账户";
    }

    const syncRel = fmtRelativeTime(bSum.last_checked_at);
    $("walKpiSync").textContent = `${allBals.length} 个`;
    $("walKpiSyncSub").textContent = `${bSum.api_count || 0} 自动 · ${bSum.manual_count || 0} 手动 · ${syncRel}`;

    const q = state.balQuery.trim().toLowerCase();
    const filtered = allBals.filter(b => {
      if (!matchesBalCategory(b, state.balCat)) return false;
      if (state.balScope === "active" && !isActiveWallet(b)) return false;
      if (state.balScope === "zero" && (isActiveWallet(b) || b.balance === null || b.balance === undefined)) return false;
      if (state.balScope === "manual" && (isActiveWallet(b) || (b.balance !== null && b.balance !== undefined))) return false;
      if (q) {
        const hay = [b.display_name, b.provider, b.detail, b.currency, CAT_LBL[b.category] || ""].join(" ").toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });

    // Natural single-list order: fiat balance DESC -> CU -> free quota / promo -> $0 -> console/manual
    function walletRank(b) {
      if (hasPositiveBalance(b) && (b.currency || "").toUpperCase() !== "CU") return 0;
      if (hasPositiveBalance(b)) return 1;
      if (b.granted_balance !== null && b.granted_balance !== undefined && Number(b.granted_balance) > 0) return 2;
      if (b.source === "api" && b.status === "ok" && (b.balance === null || b.balance === undefined)) return 3;
      if (b.balance !== null && b.balance !== undefined) return 4;
      return 5;
    }

    const sorted = filtered.slice().sort((a, b) => {
      const ra = walletRank(a);
      const rb = walletRank(b);
      if (ra !== rb) return ra - rb;
      if (ra === 0) return Number(b.balance_usd || 0) - Number(a.balance_usd || 0);
      if (ra === 1) return Number(b.balance || 0) - Number(a.balance || 0);
      if (ra === 2) return Number(b.granted_balance || 0) - Number(a.granted_balance || 0);
      return a.id - b.id;
    });

    const body = $("walletLedgerBody");
    if (!sorted.length) {
      body.innerHTML = `<div class="empty-state">当前筛选条件下暂无钱包记录</div>`;
      return;
    }

    body.innerHTML = sorted.map(b => renderWalletRow(b, !isActiveWallet(b))).join("");
  }

  // --- Right Slide-Over Drawers & Inline 2-Click Delete ---
  function resetDelConfirm(kind) {
    clearTimeout(state.delTimers[kind]);
    state.delTimers[kind] = null;
    const btn = $(kind === "sub" ? "subDelBtn" : "balDelBtn");
    if (btn) {
      btn.dataset.confirming = "0";
      btn.classList.remove("is-confirming");
      btn.textContent = "删除";
    }
  }

  function closeDrawers() {
    ["subDrawerMask", "balDrawerMask"].forEach(id => {
      const m = $(id);
      m.classList.remove("open");
      m.setAttribute("aria-hidden", "true");
    });
    resetDelConfirm("sub");
    resetDelConfirm("bal");
  }

  function openSubDrawer(id) {
    closeDrawers();
    const form = $("subForm");
    form.reset();
    const delBtn = $("subDelBtn");

    if (id === null || id === undefined) {
      $("sEditId").value = "";
      $("subDrawerTitle").textContent = "新增订阅";
      $("subDrawerSub").textContent = "";
      $("sCat").value = "ai";
      $("sStatus").value = "auto_renew";
      $("sCur").value = "USD";
      $("sCycle").value = "monthly";
      $("sPrice").value = "0";
      delBtn.style.display = "none";
    } else {
      const it = state.subs.find(x => x.id === Number(id));
      if (!it) return;
      $("sEditId").value = String(it.id);
      $("subDrawerTitle").textContent = "编辑订阅";
      $("subDrawerSub").textContent = `#${it.id} · ${it.name}`;
      $("sName").value = it.name || "";
      $("sCat").value = it.category || "other";
      $("sStatus").value = it.status || "auto_renew";
      $("sRegion").value = it.region || "";
      $("sTier").value = it.plan_tier || "";
      $("sPrice").value = it.price ?? 0;
      $("sCur").value = it.currency || "USD";
      $("sCycle").value = it.cycle || "monthly";
      $("sBday").value = it.billing_day ?? "";
      $("sStart").value = it.start_date || "";
      $("sDue").value = it.next_due_date || "";
      $("sPay").value = it.payment_method || "";
      $("sBundle").value = it.bundle_group || "";
      $("sUrl").value = it.url || "";
      $("sNote").value = it.note || "";
      delBtn.style.display = "inline-flex";
    }

    const mask = $("subDrawerMask");
    mask.classList.add("open");
    mask.setAttribute("aria-hidden", "false");
    setTimeout(() => $("sName").focus(), 40);
  }

  function openBalDrawer(id) {
    closeDrawers();
    const form = $("balForm");
    form.reset();
    const delBtn = $("balDelBtn");

    if (id === null || id === undefined) {
      $("bEditId").value = "";
      $("balDrawerTitle").textContent = "新增钱包 / 算力";
      $("balDrawerSub").textContent = "";
      $("bCat").value = "ai";
      $("bCur").value = "USD";
      $("bSrc").value = "manual";
      delBtn.style.display = "none";
    } else {
      const b = state.bals.find(x => x.id === Number(id));
      if (!b) return;
      $("bEditId").value = String(b.id);
      $("balDrawerTitle").textContent = "编辑钱包";
      $("balDrawerSub").textContent = `${b.provider} · ${b.display_name}`;
      $("bName").value = b.display_name || "";
      $("bProv").value = b.provider || "";
      $("bCat").value = b.category || "ai";
      $("bAmt").value = b.balance !== null && b.balance !== undefined ? String(b.balance) : "";
      $("bCur").value = b.currency || "USD";
      $("bSrc").value = b.source || "manual";
      $("bUrl").value = b.console_url || "";
      $("bDetail").value = b.detail || "";
      delBtn.style.display = "inline-flex";
    }

    const mask = $("balDrawerMask");
    mask.classList.add("open");
    mask.setAttribute("aria-hidden", "false");
    setTimeout(() => $("bName").focus(), 40);
  }

  async function submitSub(e) {
    e.preventDefault();
    const id = $("sEditId").value;
    const bdayRaw = $("sBday").value.trim();
    const body = {
      name: $("sName").value,
      category: $("sCat").value,
      status: $("sStatus").value,
      region: $("sRegion").value,
      plan_tier: $("sTier").value,
      price: parseFloat($("sPrice").value || "0"),
      currency: $("sCur").value,
      cycle: $("sCycle").value,
      billing_day: bdayRaw ? parseInt(bdayRaw, 10) : null,
      start_date: $("sStart").value,
      next_due_date: $("sDue").value,
      payment_method: $("sPay").value,
      bundle_group: $("sBundle").value,
      url: $("sUrl").value,
      note: $("sNote").value
    };

    const btn = $("subSaveBtn");
    btn.disabled = true;
    try {
      const res = await fetch(id ? `/api/subscriptions/${id}` : "/api/subscriptions", {
        method: id ? "PUT" : "POST",
        headers: { "Content-Type": "application/json", "X-Admin-Pass": getPass() },
        body: JSON.stringify(body)
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        toast("保存失败：" + (data.error || res.status));
        if (res.status === 401) { closeDrawers(); openAuthModal(); }
        return;
      }
      closeDrawers();
      toast(id ? "订阅已更新" : "新订阅已保存");
      await loadAll(false);
    } catch {
      toast("网络请求失败，请稍后重试");
    } finally {
      btn.disabled = false;
    }
  }

  async function submitBal(e) {
    e.preventDefault();
    const id = $("bEditId").value;
    const existing = id ? state.bals.find(x => x.id === Number(id)) : null;
    const amtRaw = $("bAmt").value.trim();
    const body = {
      display_name: $("bName").value,
      provider: $("bProv").value.trim(),
      category: $("bCat").value,
      balance: amtRaw === "" ? null : parseFloat(amtRaw),
      currency: $("bCur").value,
      granted_balance: existing ? existing.granted_balance : null,
      topped_up_balance: existing ? existing.topped_up_balance : null,
      pending_charges: existing ? existing.pending_charges : null,
      source: $("bSrc").value,
      status: amtRaw === "" ? (existing && existing.status === "unsupported" ? "unsupported" : "manual") : "ok",
      console_url: $("bUrl").value,
      detail: $("bDetail").value
    };

    const btn = $("balSaveBtn");
    btn.disabled = true;
    try {
      const res = await fetch(id ? `/api/balances/${id}` : "/api/balances", {
        method: id ? "PUT" : "POST",
        headers: { "Content-Type": "application/json", "X-Admin-Pass": getPass() },
        body: JSON.stringify(body)
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        toast("保存失败：" + (data.error || res.status));
        if (res.status === 401) { closeDrawers(); openAuthModal(); }
        return;
      }
      closeDrawers();
      toast(id ? "钱包已更新" : "新钱包已保存");
      await loadAll(false);
    } catch {
      toast("网络请求失败，请稍后重试");
    } finally {
      btn.disabled = false;
    }
  }

  async function handleInlineDelete(kind) {
    const btn = $(kind === "sub" ? "subDelBtn" : "balDelBtn");
    const id = $(kind === "sub" ? "sEditId" : "bEditId").value;
    if (!id) return;

    if (btn.dataset.confirming !== "1") {
      btn.dataset.confirming = "1";
      btn.classList.add("is-confirming");
      btn.textContent = "再点一次确认删除";
      clearTimeout(state.delTimers[kind]);
      state.delTimers[kind] = setTimeout(() => resetDelConfirm(kind), 4200);
      return;
    }

    resetDelConfirm(kind);
    btn.disabled = true;
    try {
      const url = kind === "sub" ? `/api/subscriptions/${id}` : `/api/balances/${id}`;
      const res = await fetch(url, {
        method: "DELETE",
        headers: { "X-Admin-Pass": getPass() }
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        toast("删除失败：" + (data.error || res.status));
        if (res.status === 401) { closeDrawers(); openAuthModal(); }
        return;
      }
      closeDrawers();
      toast("记录已删除");
      await loadAll(false);
    } catch {
      toast("网络请求失败，请稍后重试");
    } finally {
      btn.disabled = false;
    }
  }

  // --- Data Sync ---
  let lastFetchTs = 0;
  async function loadAll(showToast = false) {
    const dot = $("pgDot");
    try {
      const fetchOpts = { cache: "no-store" };
      const [hRes, sRes, bRes] = await Promise.all([
        fetch("/health", fetchOpts),
        fetch("/api/subscriptions", fetchOpts),
        fetch("/api/balances", fetchOpts)
      ]);
      lastFetchTs = Date.now();

      if (hRes.ok) {
        const h = await hRes.json();
        const ver = String(h.postgres_version || "").split(" ")[0];
        dot.classList.remove("err");
        dot.classList.add("ok");
        dot.title = ver ? `数据库在线 · PostgreSQL ${ver}` : "数据库在线";
      } else {
        dot.classList.remove("ok");
        dot.classList.add("err");
        dot.title = "数据库连接异常";
      }

      if (sRes.ok) {
        const sData = await sRes.json();
        state.subs = sData.items || [];
        state.subSummary = sData.summary || {};
      }
      if (bRes.ok) {
        const bData = await bRes.json();
        state.bals = bData.items || [];
        state.balSummary = bData.summary || {};
      }

      updateAuthUI();
      renderNavCounts();
      renderOverview();
      renderSubs();
      renderWallets();

      if (showToast) toast("数据已同步刷新");
    } catch {
      dot.classList.remove("ok");
      dot.classList.add("err");
      dot.title = "同步失败";
      toast("数据加载失败，请稍后重试");
    }
  }

  // --- Event Wiring ---
  function bindEvents() {
    $("brandHomeBtn").addEventListener("click", () => switchPage("overview"));

    document.querySelectorAll(".nav-tab[data-page]").forEach(btn => {
      btn.addEventListener("click", () => switchPage(btn.dataset.page));
    });

    document.querySelectorAll("[data-goto]").forEach(btn => {
      btn.addEventListener("click", () => switchPage(btn.dataset.goto));
    });

    // Overview clickable KPI cards
    $("kpiBalCard").addEventListener("click", () => switchPage("wallets"));
    $("kpiBalCard").addEventListener("keydown", e => {
      if (e.key === "Enter" || e.key === " ") { e.preventDefault(); switchPage("wallets"); }
    });
    $("kpiCuCard").addEventListener("click", () => switchPage($("kpiCuCard").dataset.target || "wallets"));
    $("kpiCuCard").addEventListener("keydown", e => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        switchPage($("kpiCuCard").dataset.target || "wallets");
      }
    });

    // Skin selector & mode toggle
    $("skinBtn").addEventListener("click", e => {
      e.stopPropagation();
      toggleSkinMenu();
    });
    $("skinList").addEventListener("click", e => {
      const item = e.target.closest(".skin-item[data-skin-id]");
      if (item) applySkin(item.dataset.skinId, { useNaturalMode: true, notify: true });
    });
    document.addEventListener("click", e => {
      if (!$("skinWrap").contains(e.target)) closeSkinMenu();
    });
    $("modeBtn").addEventListener("click", toggleMode);

    // Header auth & primary CTA
    $("authBtn").addEventListener("click", openAuthModal);
    $("primaryAddBtn").addEventListener("click", openPrimaryCreate);

    // Refresh buttons
    $("ovRefreshBtn").addEventListener("click", () => loadAll(true));
    $("balRefreshBtn").addEventListener("click", () => loadAll(true));

    // Subscriptions filters
    $("subStatusTabs").addEventListener("click", e => {
      const btn = e.target.closest("[data-sub-status]");
      if (!btn) return;
      state.subStatus = btn.dataset.subStatus;
      $("subStatusTabs").querySelectorAll("[data-sub-status]").forEach(b => {
        const active = b === btn;
        b.classList.toggle("active", active);
        b.setAttribute("aria-selected", String(active));
      });
      renderSubs();
    });
    $("subCatFilter").addEventListener("change", e => {
      state.subCat = e.target.value;
      renderSubs();
    });
    $("subSort").addEventListener("change", e => {
      state.subSort = e.target.value;
      renderSubs();
    });
    $("subSearch").addEventListener("input", e => {
      state.subQuery = e.target.value;
      renderSubs();
    });

    // Wallets filters & collapse
    $("balScopeTabs").addEventListener("click", e => {
      const btn = e.target.closest("[data-bal-scope]");
      if (!btn) return;
      state.balScope = btn.dataset.balScope;
      $("balScopeTabs").querySelectorAll("[data-bal-scope]").forEach(b => {
        const active = b === btn;
        b.classList.toggle("active", active);
        b.setAttribute("aria-selected", String(active));
      });
      renderWallets();
    });
    $("balCatFilter").addEventListener("change", e => {
      state.balCat = e.target.value;
      renderWallets();
    });
    $("balSearch").addEventListener("input", e => {
      state.balQuery = e.target.value;
      renderWallets();
    });

    // Delegated row/card clicks -> open right slide-over drawer
    function handleDelegatedClick(e) {
      if (e.target.closest("a.ext-link")) return;
      const subEl = e.target.closest("[data-sub-id]");
      if (subEl) { openSubDrawer(Number(subEl.dataset.subId)); return; }
      const balEl = e.target.closest("[data-bal-id]");
      if (balEl) { openBalDrawer(Number(balEl.dataset.balId)); }
    }

    function handleDelegatedKey(e) {
      if (e.key !== "Enter" && e.key !== " ") return;
      if (e.target.closest("a.ext-link")) return;
      const subEl = e.target.closest("[data-sub-id]");
      if (subEl) { e.preventDefault(); openSubDrawer(Number(subEl.dataset.subId)); return; }
      const balEl = e.target.closest("[data-bal-id]");
      if (balEl) { e.preventDefault(); openBalDrawer(Number(balEl.dataset.balId)); }
    }

    ["ovTimelineList", "ovWalletList", "subLedgerBody", "walletLedgerBody"].forEach(id => {
      const el = $(id);
      el.addEventListener("click", handleDelegatedClick);
      el.addEventListener("keydown", handleDelegatedKey);
    });

    // Drawers close, submit, inline delete
    document.querySelectorAll("[data-close-drawer]").forEach(btn => {
      btn.addEventListener("click", closeDrawers);
    });
    ["subDrawerMask", "balDrawerMask"].forEach(id => {
      $(id).addEventListener("click", e => {
        if (e.target.id === id) closeDrawers();
      });
    });
    $("subForm").addEventListener("submit", submitSub);
    $("balForm").addEventListener("submit", submitBal);
    $("subDelBtn").addEventListener("click", () => handleInlineDelete("sub"));
    $("balDelBtn").addEventListener("click", () => handleInlineDelete("bal"));

    // Auth modal
    $("authCloseBtn").addEventListener("click", closeAuthModal);
    $("authCancelBtn").addEventListener("click", closeAuthModal);
    $("authMask").addEventListener("click", e => {
      if (e.target.id === "authMask") closeAuthModal();
    });
    $("authForm").addEventListener("submit", e => {
      e.preventDefault();
      const v = $("authInput").value.trim();
      try {
        if (v) localStorage.setItem("subledger_pass", v);
        else localStorage.removeItem("subledger_pass");
      } catch {}
      updateAuthUI();
      closeAuthModal();
      toast(v ? "管理口令已保存" : "已清除本地口令");
    });

    // Keyboard shortcuts
    document.addEventListener("keydown", e => {
      if (e.key === "Escape") {
        closeSkinMenu();
        closeDrawers();
        closeAuthModal();
        return;
      }

      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        closeDrawers();
        closeAuthModal();
        closeSkinMenu();
        focusSearch();
        return;
      }

      if (e.metaKey || e.ctrlKey || e.altKey) return;
      const tag = (document.activeElement?.tagName || "").toLowerCase();
      if (["input", "textarea", "select"].includes(tag)) return;
      if (document.querySelector(".drawer-mask.open, .modal-mask.open")) return;

      const k = e.key;
      const kl = k.toLowerCase();
      if (k === "1") { e.preventDefault(); switchPage("overview"); }
      else if (k === "2") { e.preventDefault(); switchPage("subs"); }
      else if (k === "3") { e.preventDefault(); switchPage("wallets"); }
      else if (k === "[") { e.preventDefault(); stepSkin(-1); }
      else if (k === "]") { e.preventDefault(); stepSkin(1); }
      else if (kl === "t") { e.preventDefault(); toggleMode(); }
      else if (kl === "n") { e.preventDefault(); openPrimaryCreate(); }
      else if (k === "/") { e.preventDefault(); focusSearch(); }
    });
  }

  // Expose minimal helpers for debugging or skin hooks if needed
  window.SubLedger = {
    switchPage,
    applySkin,
    toggleMode,
    openSubDrawer,
    openBalDrawer,
    loadAll
  };

  // --- Boot ---
  renderSkinMenu();
  bindEvents();
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden && Date.now() - lastFetchTs > 15000) {
      loadAll(false);
    }
  });
  loadAll(false);
})();
