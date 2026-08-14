// GoDPI shadcn Controller

let currentStatus = {
  isRunning: false,
  host: '127.0.0.1',
  port: 8080,
  mode: 'chunked',
  dohUrl: 'https://1.1.1.1/dns-query',
  enableDoh: true,
  autoProxy: true,
  uptimeSec: 0
};

let currentConfig = {
  host: '127.0.0.1',
  port: 8080,
  mode: 'chunked',
  chunkSize: 20,
  delayMs: 2,
  splitOffset: 0,
  fakePacket: false,
  dohUrl: 'https://1.1.1.1/dns-query',
  enableDoh: true,
  autoProxy: true,
  autoStart: false
};

let currentFilter = 'all';
let allLogs = [];

// DOM Elements
const powerBtn = document.getElementById('power-toggle-btn');
const powerLabel = document.getElementById('power-btn-label');
const connTitle = document.getElementById('conn-title');
const connSubtitle = document.getElementById('conn-subtitle');
const headerStatusPill = document.getElementById('header-status-pill');
const headerStatusText = document.getElementById('header-status-text');
const badgeBypassMode = document.getElementById('badge-bypass-mode');

const statTotalReqs = document.getElementById('stat-total-reqs');
const statUptime = document.getElementById('stat-uptime');
const statActiveConn = document.getElementById('stat-active-conn');
const statProxyAddr = document.getElementById('stat-proxy-addr');
const quickDnsBadge = document.getElementById('quick-dns-badge');
const quickProxyBadge = document.getElementById('quick-proxy-badge');
const statProtocolStatus = document.getElementById('stat-protocol-status');
const statProtocolSub = document.getElementById('stat-protocol-sub');

const logsConsole = document.getElementById('logs-console');
const logSearchInput = document.getElementById('log-search-input');
const autoscrollCheck = document.getElementById('autoscroll-check');
const clearLogsBtn = document.getElementById('clear-logs-btn');

const appToast = document.getElementById('app-toast');

// Settings Form Elements
const cfgMode = document.getElementById('cfg-mode');
const cfgChunkSize = document.getElementById('cfg-chunk-size');
const valChunkSize = document.getElementById('val-chunk-size');
const cfgDelay = document.getElementById('cfg-delay');
const valDelay = document.getElementById('val-delay');
const cfgFake = document.getElementById('cfg-fake');
const cfgEnableDoh = document.getElementById('cfg-enable-doh');
const cfgDohUrl = document.getElementById('cfg-doh-url');
const cfgHost = document.getElementById('cfg-host');
const cfgPort = document.getElementById('cfg-port');
const cfgAutoProxy = document.getElementById('cfg-auto-proxy');
const cfgAutoStart = document.getElementById('cfg-auto-start');
const saveSettingsBtn = document.getElementById('save-settings-btn');
const copyCryptoBtn = document.getElementById('copy-crypto-btn');

// Initialize Wails Interface
window.addEventListener('DOMContentLoaded', async () => {
  setupTabs();
  setupSettingsUI();
  setupLogsUI();
  setupPowerToggle();

  // Load initial settings and status from Go backend
  await loadBackendData();

  // Setup Wails runtime listeners
  if (window.runtime && window.runtime.EventsOn) {
    window.runtime.EventsOn('status-updated', (status) => {
      updateStatusUI(status);
    });

    window.runtime.EventsOn('stats-updated', (stats) => {
      updateStatsUI(stats);
    });

    window.runtime.EventsOn('new-log', (entry) => {
      appendLog(entry);
    });

    window.runtime.EventsOn('logs-cleared', () => {
      allLogs = [];
      renderLogs();
    });
  }
});

async function loadBackendData() {
  if (window.go && window.go.main && window.go.main.App) {
    try {
      const cfg = await window.go.main.App.GetConfig();
      if (cfg) {
        currentConfig = cfg;
        populateSettingsForm(cfg);
      }

      const status = await window.go.main.App.GetStatus();
      if (status) {
        updateStatusUI(status);
      }

      const logs = await window.go.main.App.GetLogs();
      if (logs && Array.isArray(logs)) {
        allLogs = logs;
        renderLogs();
      }
    } catch (err) {
      console.error('Failed to load data from Go backend:', err);
    }
  } else {
    // Fallback/Mock mode for browser preview
    populateSettingsForm(currentConfig);
    updateStatusUI(currentStatus);
  }
}

// Power Toggle Action
function setupPowerToggle() {
  powerBtn.addEventListener('click', async () => {
    if (powerBtn.disabled) return;
    powerBtn.disabled = true;

    try {
      if (!currentStatus.isRunning) {
        readConfigFromForm();
        if (window.go && window.go.main && window.go.main.App) {
          const newStatus = await window.go.main.App.StartProxy(currentConfig);
          updateStatusUI(newStatus);
        } else {
          currentStatus.isRunning = true;
          updateStatusUI(currentStatus);
        }
        showToast('DPI Protection Activated');
      } else {
        if (window.go && window.go.main && window.go.main.App) {
          await window.go.main.App.StopProxy();
          const newStatus = await window.go.main.App.GetStatus();
          updateStatusUI(newStatus);
        } else {
          currentStatus.isRunning = false;
          updateStatusUI(currentStatus);
        }
        showToast('DPI Protection Stopped');
      }
    } catch (err) {
      showToast('Error: ' + err);
    } finally {
      powerBtn.disabled = false;
    }
  });
}

// UI State Updates
function updateStatusUI(status) {
  if (!status) return;
  currentStatus = status;

  if (status.isRunning) {
    powerBtn.classList.add('connected');
    powerLabel.textContent = 'Protection Active';
    connTitle.textContent = 'DPI Protection Active';
    connSubtitle.textContent = 'Encrypted DoH and packet fragmentation are currently active.';
    
    headerStatusPill.classList.add('connected');
    headerStatusText.textContent = 'Connected';

    statProtocolStatus.textContent = 'Active & Bypassing';
    statProtocolStatus.style.color = '#10b981';
    statProtocolSub.textContent = `Mode: ${(status.mode || 'chunked').toUpperCase()}`;
  } else {
    powerBtn.classList.remove('connected');
    powerLabel.textContent = 'Click to Connect';
    connTitle.textContent = 'DPI Protection Inactive';
    connSubtitle.textContent = 'Packet fragmentation and DoH DNS resolver are idle.';
    
    headerStatusPill.classList.remove('connected');
    headerStatusText.textContent = 'Disconnected';

    statProtocolStatus.textContent = 'Standby';
    statProtocolStatus.style.color = '#fafafa';
    statProtocolSub.textContent = 'Ready to activate';
  }

  // Update badges
  badgeBypassMode.textContent = `Mode: ${(status.mode || 'chunked').toUpperCase()}`;
  statProxyAddr.textContent = `${status.host || '127.0.0.1'}:${status.port || 8080}`;
  quickDnsBadge.textContent = status.enableDoh ? (status.dohUrl && status.dohUrl.includes('1.1.1.1') ? 'Cloudflare DoH' : (status.dohUrl && status.dohUrl.includes('google') ? 'Google DoH' : 'Custom DoH')) : 'System DNS';
  quickProxyBadge.textContent = status.autoProxy ? 'Automatic' : 'Manual';

  if (status.uptimeSec !== undefined) {
    statUptime.textContent = formatUptime(status.uptimeSec);
  }
}

function updateStatsUI(stats) {
  if (!stats) return;
  if (stats.totalRequests !== undefined) {
    statTotalReqs.textContent = stats.totalRequests.toLocaleString();
  }
  if (stats.activeConnections !== undefined) {
    statActiveConn.textContent = stats.activeConnections.toLocaleString();
  }
}

function formatUptime(seconds) {
  const hrs = Math.floor(seconds / 3600);
  const mins = Math.floor((seconds % 3600) / 60);
  const secs = seconds % 60;
  return `${String(hrs).padStart(2, '0')}:${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
}

// Tabs Controller
function setupTabs() {
  const tabButtons = document.querySelectorAll('.tab-trigger');
  const views = document.querySelectorAll('.tab-pane');

  tabButtons.forEach(btn => {
    btn.addEventListener('click', () => {
      const tabId = btn.getAttribute('data-tab');
      tabButtons.forEach(b => b.classList.remove('active'));
      views.forEach(v => v.classList.remove('active'));

      btn.classList.add('active');
      const targetView = document.getElementById(`view-${tabId}`);
      if (targetView) targetView.classList.add('active');
    });
  });
}

// Settings Form Handlers
function setupSettingsUI() {
  cfgChunkSize.addEventListener('input', (e) => {
    valChunkSize.textContent = `${e.target.value} B`;
  });

  cfgDelay.addEventListener('input', (e) => {
    valDelay.textContent = `${e.target.value} ms`;
  });

  // DoH Presets
  const presetChips = document.querySelectorAll('.preset-chip');
  presetChips.forEach(chip => {
    chip.addEventListener('click', () => {
      presetChips.forEach(b => b.classList.remove('active'));
      chip.classList.add('active');
      cfgDohUrl.value = chip.getAttribute('data-url');
    });
  });

  // Save Settings
  saveSettingsBtn.addEventListener('click', async () => {
    readConfigFromForm();
    if (window.go && window.go.main && window.go.main.App) {
      try {
        await window.go.main.App.SaveConfig(currentConfig);
        showToast('Settings saved successfully');
      } catch (err) {
        showToast('Error saving: ' + err);
      }
    } else {
      showToast('Settings saved');
    }
  });

  // Restore Network Settings
  const restoreNetworkBtn = document.getElementById('restore-network-btn');
  if (restoreNetworkBtn) {
    restoreNetworkBtn.addEventListener('click', async () => {
      restoreNetworkBtn.disabled = true;
      try {
        if (window.go && window.go.main && window.go.main.App) {
          await window.go.main.App.RestoreNetwork();
          const status = await window.go.main.App.GetStatus();
          updateStatusUI(status);
        } else {
          currentStatus.isRunning = false;
          updateStatusUI(currentStatus);
        }
        showToast('Network settings restored cleanly');
      } catch (err) {
        showToast('Error restoring network: ' + err);
      } finally {
        restoreNetworkBtn.disabled = false;
      }
    });
  }

  // Copy Crypto Address
  copyCryptoBtn.addEventListener('click', () => {
    const addr = document.getElementById('crypto-addr').textContent;
    navigator.clipboard.writeText(addr).then(() => {
      showToast('Wallet address copied');
    });
  });
}

function populateSettingsForm(cfg) {
  cfgMode.value = cfg.mode || 'chunked';
  cfgChunkSize.value = cfg.chunkSize || 20;
  valChunkSize.textContent = `${cfg.chunkSize || 20} B`;
  cfgDelay.value = cfg.delayMs || 2;
  valDelay.textContent = `${cfg.delayMs || 2} ms`;
  cfgFake.checked = !!cfg.fakePacket;
  cfgEnableDoh.checked = cfg.enableDoh !== false;
  cfgDohUrl.value = cfg.dohUrl || 'https://1.1.1.1/dns-query';
  cfgHost.value = cfg.host || '127.0.0.1';
  cfgPort.value = cfg.port || 8080;
  cfgAutoProxy.checked = cfg.autoProxy !== false;
  cfgAutoStart.checked = !!cfg.autoStart;

  // Match preset buttons
  const presetChips = document.querySelectorAll('.preset-chip');
  presetChips.forEach(chip => {
    if (chip.getAttribute('data-url') === cfg.dohUrl) {
      chip.classList.add('active');
    } else {
      chip.classList.remove('active');
    }
  });
}

function readConfigFromForm() {
  currentConfig = {
    mode: cfgMode.value,
    chunkSize: parseInt(cfgChunkSize.value, 10) || 20,
    delayMs: parseInt(cfgDelay.value, 10) || 2,
    splitOffset: 0,
    fakePacket: cfgFake.checked,
    enableDoh: cfgEnableDoh.checked,
    dohUrl: cfgDohUrl.value.trim() || 'https://1.1.1.1/dns-query',
    host: cfgHost.value.trim() || '127.0.0.1',
    port: parseInt(cfgPort.value, 10) || 8080,
    autoProxy: cfgAutoProxy.checked,
    autoStart: cfgAutoStart.checked
  };
}

// Logs Console Handlers
function setupLogsUI() {
  const chips = document.querySelectorAll('.chip');
  chips.forEach(chip => {
    chip.addEventListener('click', () => {
      chips.forEach(p => p.classList.remove('active'));
      chip.classList.add('active');
      currentFilter = chip.getAttribute('data-filter');
      renderLogs();
    });
  });

  logSearchInput.addEventListener('input', () => {
    renderLogs();
  });

  clearLogsBtn.addEventListener('click', async () => {
    if (window.go && window.go.main && window.go.main.App) {
      await window.go.main.App.ClearLogs();
    } else {
      allLogs = [];
      renderLogs();
    }
    showToast('Logs cleared');
  });
}

function appendLog(entry) {
  allLogs.push(entry);
  if (allLogs.length > 500) {
    allLogs.shift();
  }

  if (matchesFilter(entry)) {
    const el = createLogElement(entry);
    logsConsole.appendChild(el);
    if (autoscrollCheck.checked) {
      logsConsole.scrollTop = logsConsole.scrollHeight;
    }
  }
}

function renderLogs() {
  logsConsole.innerHTML = '';
  const filtered = allLogs.filter(matchesFilter);
  filtered.forEach(entry => {
    logsConsole.appendChild(createLogElement(entry));
  });
  if (autoscrollCheck.checked) {
    logsConsole.scrollTop = logsConsole.scrollHeight;
  }
}

function matchesFilter(entry) {
  const searchTerm = logSearchInput.value.toLowerCase().trim();
  if (searchTerm) {
    const targetMatch = (entry.target || '').toLowerCase().includes(searchTerm);
    const msgMatch = (entry.message || '').toLowerCase().includes(searchTerm);
    if (!targetMatch && !msgMatch) return false;
  }

  if (currentFilter === 'all') return true;
  if (currentFilter === 'bypass') return entry.type === 'bypass';
  if (currentFilter === 'error') return entry.type === 'error' || entry.type === 'warning';
  if (currentFilter === 'system') return entry.type === 'info' || entry.type === 'success';
  return true;
}

function createLogElement(entry) {
  const div = document.createElement('div');
  div.className = 'log-line';

  const timeSpan = document.createElement('span');
  timeSpan.className = 'line-time';
  timeSpan.textContent = entry.timestamp;

  const badgeSpan = document.createElement('span');
  badgeSpan.className = `tag-badge ${entry.type === 'bypass' ? 'tag-bypass' : entry.type === 'error' ? 'tag-error' : 'tag-system'}`;
  badgeSpan.textContent = (entry.type || 'INFO').toUpperCase();

  const targetSpan = document.createElement('span');
  targetSpan.className = 'line-target';
  targetSpan.textContent = entry.target ? `[${entry.target}]` : '';

  const msgSpan = document.createElement('span');
  msgSpan.className = 'line-message';
  msgSpan.textContent = entry.message;

  div.appendChild(timeSpan);
  div.appendChild(badgeSpan);
  if (entry.target) div.appendChild(targetSpan);
  div.appendChild(msgSpan);

  return div;
}

function showToast(message) {
  appToast.textContent = message;
  appToast.classList.add('show');
  setTimeout(() => {
    appToast.classList.remove('show');
  }, 2200);
}
