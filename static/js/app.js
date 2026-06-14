const API = '';
let currentUser = null;

// ── Storage ─────────────────────────────────────────────
function saveSession(user) {
  localStorage.setItem('habit_user', JSON.stringify(user));
}
function loadSession() {
  try { return JSON.parse(localStorage.getItem('habit_user')); } catch { return null; }
}
function clearSession() {
  localStorage.removeItem('habit_user');
}

// ── API helpers ──────────────────────────────────────────
async function api(method, path, body) {
  const opts = {
    method,
    headers: { 'Content-Type': 'application/json' },
  };
  if (currentUser) opts.headers['X-User-ID'] = currentUser.id;
  if (body !== undefined) opts.body = JSON.stringify(body);
  const res = await fetch(API + path, opts);
  if (res.status === 204) return null;
  return res.json();
}

// ── Date helpers ─────────────────────────────────────────
const DAYS_SHORT = ['sun','mon','tue','wed','thu','fri','sat'];
const DAYS_LABEL = { mon:'Mon',tue:'Tue',wed:'Wed',thu:'Thu',fri:'Fri',sat:'Sat',sun:'Sun' };
function todayStr() {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}`;
}
function fmtDate(dateStr) {
  const d = new Date(dateStr + 'T00:00:00');
  return d.toLocaleDateString(undefined, { weekday:'short', month:'short', day:'numeric' });
}

// ── Login Screen ─────────────────────────────────────────
function renderLogin() {
  document.getElementById('app').innerHTML = `
    <div id="login-screen">
      <div id="login-box">
        <h1>Habit Tracker</h1>
        <p class="login-sub">Choose your profile to continue</p>
        <ul id="user-list"></ul>
        <div id="create-user-form">
          <input id="new-user-name" type="text" placeholder="New profile name..." maxlength="30" />
          <button id="btn-create-user" class="btn-primary">Create</button>
        </div>
      </div>
    </div>
  `;
  loadUsers();
  document.getElementById('btn-create-user').onclick = createUser;
  document.getElementById('new-user-name').addEventListener('keydown', e => {
    if (e.key === 'Enter') createUser();
  });
}

async function loadUsers() {
  const users = await api('GET', '/api/users');
  const ul = document.getElementById('user-list');
  if (!ul) return;
  ul.innerHTML = '';
  (users || []).forEach(u => {
    const li = document.createElement('li');
    li.className = 'user-item';
    li.innerHTML = `
      <div class="user-avatar" style="background:${u.avatar_color}">${u.name[0].toUpperCase()}</div>
      <span>${u.name}</span>
    `;
    li.onclick = () => login(u);
    ul.appendChild(li);
  });
}

async function createUser() {
  const input = document.getElementById('new-user-name');
  const name = input.value.trim();
  if (!name) return;
  const colors = ['#6366f1','#ec4899','#f59e0b','#10b981','#3b82f6','#ef4444','#8b5cf6'];
  const avatar_color = colors[Math.floor(Math.random() * colors.length)];
  const user = await api('POST', '/api/users', { name, avatar_color });
  if (user && user.id) {
    input.value = '';
    login(user);
  }
}

function login(user) {
  currentUser = user;
  saveSession(user);
  renderApp();
}

function logout() {
  currentUser = null;
  clearSession();
  renderLogin();
}

// ── App ───────────────────────────────────────────────────
function renderApp() {
  document.getElementById('app').innerHTML = `
    <header>
      <div id="header-top">
        <h1>Habits</h1>
        <button id="btn-logout" title="Switch profile">
          <div class="user-avatar sm" style="background:${currentUser.avatar_color}">${currentUser.name[0].toUpperCase()}</div>
        </button>
      </div>
      <nav>
        <button class="tab active" data-tab="today">Today</button>
        <button class="tab" data-tab="history">History</button>
        <button class="tab" data-tab="manage">Manage</button>
      </nav>
    </header>

    <main>
      <section id="tab-today" class="tab-content active">
        <div id="today-date"></div>
        <div id="today-progress">
          <div id="progress-bar-wrap"><div id="progress-bar"></div></div>
          <span id="progress-label"></span>
        </div>
        <ul id="habit-list"></ul>
        <p id="today-empty" class="empty hidden">No habits scheduled for today.<br>Add some in <strong>Manage</strong>.</p>
      </section>

      <section id="tab-history" class="tab-content hidden">
        <h2>Last 30 days</h2>
        <div id="history-grid"></div>
        <div id="history-legend"></div>
      </section>

      <section id="tab-manage" class="tab-content hidden">
        <button id="btn-add" class="btn-primary">+ New Habit</button>
        <ul id="manage-list"></ul>
        <p id="manage-empty" class="empty hidden">No habits yet. Create your first one!</p>
      </section>
    </main>

    <div id="modal-overlay" class="hidden">
      <div id="modal">
        <h2 id="modal-title">New Habit</h2>
        <form id="habit-form">
          <label>Name
            <input id="f-name" type="text" placeholder="e.g. Morning run" required maxlength="60" />
          </label>
          <label>Color
            <input id="f-color" type="color" value="#6366f1" />
          </label>
          <label>Days</label>
          <div id="day-picker">
            ${['mon','tue','wed','thu','fri','sat','sun'].map(d =>
              `<label class="day-btn"><input type="checkbox" value="${d}" /><span>${DAYS_LABEL[d][0]}</span></label>`
            ).join('')}
          </div>
          <label class="daily-row">
            <input id="f-daily" type="checkbox" checked />
            Every day
          </label>
          <div class="modal-actions">
            <button type="button" id="btn-cancel">Cancel</button>
            <button type="submit" class="btn-primary">Save</button>
          </div>
        </form>
      </div>
    </div>
  `;

  // Tab switching
  document.querySelectorAll('.tab').forEach(btn => {
    btn.onclick = () => {
      document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
      document.querySelectorAll('.tab-content').forEach(s => s.classList.add('hidden'));
      btn.classList.add('active');
      const tab = document.getElementById('tab-' + btn.dataset.tab);
      tab.classList.remove('hidden');
      if (btn.dataset.tab === 'today') loadToday();
      if (btn.dataset.tab === 'history') loadHistory();
      if (btn.dataset.tab === 'manage') loadManage();
    };
  });

  document.getElementById('btn-logout').onclick = logout;
  document.getElementById('btn-add').onclick = () => openModal(null);
  document.getElementById('btn-cancel').onclick = closeModal;
  document.getElementById('modal-overlay').onclick = e => { if (e.target === e.currentTarget) closeModal(); };

  // Daily checkbox toggles day pickers
  document.getElementById('f-daily').onchange = function() {
    document.getElementById('day-picker').querySelectorAll('input').forEach(cb => {
      cb.disabled = this.checked;
      if (this.checked) cb.checked = false;
    });
  };

  document.getElementById('habit-form').onsubmit = saveHabit;

  loadToday();
}

// ── Today ─────────────────────────────────────────────────
async function loadToday() {
  const habits = await api('GET', '/api/today');
  const list = document.getElementById('habit-list');
  const empty = document.getElementById('today-empty');
  const dateEl = document.getElementById('today-date');
  if (!list) return;

  dateEl.textContent = new Date().toLocaleDateString(undefined, { weekday:'long', month:'long', day:'numeric' });

  list.innerHTML = '';
  if (!habits || habits.length === 0) {
    empty.classList.remove('hidden');
    setProgress(0, 0);
    return;
  }
  empty.classList.add('hidden');

  const done = habits.filter(h => h.done).length;
  setProgress(done, habits.length);

  habits.forEach(h => {
    const li = document.createElement('li');
    li.className = 'habit-item' + (h.done ? ' done' : '');
    li.innerHTML = `
      <div class="habit-dot" style="background:${h.color}"></div>
      <span class="habit-name">${esc(h.name)}</span>
      <div class="habit-check">
        <svg width="12" height="12" viewBox="0 0 12 12"><polyline points="2,6 5,9 10,3" stroke="#fff" stroke-width="2" fill="none" stroke-linecap="round" stroke-linejoin="round"/></svg>
      </div>
    `;
    li.onclick = () => toggleHabit(h, li, habits);
    list.appendChild(li);
  });
}

function setProgress(done, total) {
  const bar = document.getElementById('progress-bar');
  const label = document.getElementById('progress-label');
  if (!bar) return;
  const pct = total === 0 ? 0 : Math.round((done / total) * 100);
  bar.style.width = pct + '%';
  label.textContent = total === 0 ? '' : `${done}/${total}`;
}

async function toggleHabit(h, li, habits) {
  const today = todayStr();
  if (h.done) {
    await api('DELETE', `/api/completions/${h.id}/${today}`);
    h.done = false;
    li.classList.remove('done');
  } else {
    await api('POST', '/api/completions', { habit_id: h.id, date: today });
    h.done = true;
    li.classList.add('done');
  }
  const done = habits.filter(x => x.done).length;
  setProgress(done, habits.length);
}

// ── History ───────────────────────────────────────────────
async function loadHistory() {
  const entries = await api('GET', '/api/history');
  const grid = document.getElementById('history-grid');
  const legend = document.getElementById('history-legend');
  if (!grid || !entries) return;

  grid.innerHTML = '';
  // Reverse so oldest is top-left
  const rev = [...entries].reverse();
  rev.forEach(e => {
    const cell = document.createElement('div');
    cell.className = 'history-cell';
    const pct = e.total === 0 ? 0 : e.done / e.total;
    cell.style.background = pct === 0
      ? 'var(--surface2)'
      : `rgba(99,102,241,${0.2 + pct * 0.8})`;
    cell.title = `${fmtDate(e.date)}: ${e.done}/${e.total}`;
    grid.appendChild(cell);
  });

  legend.innerHTML = `
    <div class="history-legend-row">
      <span style="color:var(--muted);font-size:0.75rem">Less</span>
      ${[0,0.25,0.5,0.75,1].map(p =>
        `<div class="history-cell sm" style="background:${p===0?'var(--surface2)':`rgba(99,102,241,${0.2+p*0.8})`}"></div>`
      ).join('')}
      <span style="color:var(--muted);font-size:0.75rem">More</span>
    </div>
  `;
}

// ── Manage ────────────────────────────────────────────────
async function loadManage() {
  const habits = await api('GET', '/api/habits');
  const list = document.getElementById('manage-list');
  const empty = document.getElementById('manage-empty');
  if (!list) return;

  list.innerHTML = '';
  if (!habits || habits.length === 0) {
    empty.classList.remove('hidden');
    return;
  }
  empty.classList.add('hidden');

  habits.forEach(h => {
    const daysLabel = h.days === 'daily' ? 'Every day' : h.days.split(',').map(d => DAYS_LABEL[d]).join(', ');
    const li = document.createElement('li');
    li.className = 'manage-item';
    li.innerHTML = `
      <div class="habit-dot" style="background:${h.color}"></div>
      <div style="flex:1">
        <div class="habit-name">${esc(h.name)}</div>
        <div class="days-label">${daysLabel}</div>
      </div>
      <div class="manage-actions">
        <button class="btn-icon" data-edit="${h.id}">Edit</button>
        <button class="btn-icon danger" data-del="${h.id}">Delete</button>
      </div>
    `;
    li.querySelector('[data-edit]').onclick = () => openModal(h);
    li.querySelector('[data-del]').onclick = () => deleteHabit(h.id);
    list.appendChild(li);
  });
}

async function deleteHabit(id) {
  if (!confirm('Delete this habit and all its history?')) return;
  await api('DELETE', `/api/habits/${id}`);
  loadManage();
}

// ── Modal ─────────────────────────────────────────────────
let editingID = null;

function openModal(habit) {
  editingID = habit ? habit.id : null;
  document.getElementById('modal-title').textContent = habit ? 'Edit Habit' : 'New Habit';
  document.getElementById('f-name').value = habit ? habit.name : '';
  document.getElementById('f-color').value = habit ? habit.color : '#6366f1';

  const isDaily = !habit || habit.days === 'daily';
  document.getElementById('f-daily').checked = isDaily;

  document.querySelectorAll('#day-picker input').forEach(cb => {
    cb.disabled = isDaily;
    cb.checked = !isDaily && habit.days.split(',').includes(cb.value);
  });

  document.getElementById('modal-overlay').classList.remove('hidden');
  document.getElementById('f-name').focus();
}

function closeModal() {
  document.getElementById('modal-overlay').classList.add('hidden');
  editingID = null;
}

async function saveHabit(e) {
  e.preventDefault();
  const name = document.getElementById('f-name').value.trim();
  const color = document.getElementById('f-color').value;
  const isDaily = document.getElementById('f-daily').checked;
  let days = 'daily';
  if (!isDaily) {
    const checked = [...document.querySelectorAll('#day-picker input:checked')].map(cb => cb.value);
    if (checked.length === 0) { alert('Select at least one day'); return; }
    days = checked.join(',');
  }

  if (editingID) {
    await api('PUT', `/api/habits/${editingID}`, { name, color, days });
  } else {
    await api('POST', '/api/habits', { name, color, days });
  }
  closeModal();
  loadManage();
}

// ── Utilities ─────────────────────────────────────────────
function esc(s) {
  return s.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

// ── Boot ──────────────────────────────────────────────────
function boot() {
  const saved = loadSession();
  if (saved && saved.id) {
    currentUser = saved;
    renderApp();
  } else {
    renderLogin();
  }
}

if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch(() => {});
}

boot();
