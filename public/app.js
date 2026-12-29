const toast = document.querySelector('.toast');
let timer;

for (const button of document.querySelectorAll("[data-copy]")) {
  button.onclick = async () => {
    const commands = document.getElementById(button.dataset.copy);
    try {
      await navigator.clipboard.writeText(commands.textContent);
      count("copy-"+button.dataset.copy);
      toast.textContent = button.dataset.copy === 'install' ? 'Installation commands copied' : 'Command copied';
    } catch {
      window.getSelection().selectAllChildren(commands);
      toast.textContent = 'Select Copy to copy the commands';
    }
    clearTimeout(timer);
    timer = setTimeout(() => { toast.textContent = ''; }, 2200);
  };
}

// Local simulation only. The example hostname is reserved and notes stay in this tab.
const example = document.querySelector('#example');
const byId = id => document.getElementById(id);
const actions = ['edit', 'stop', 'comment'].map(byId);
const preview = document.querySelector('.canvas');
const command = byId('review').textContent;
const note = byId('note');
const field = byId('message');
const reduced = matchMedia('(prefers-reduced-motion: reduce)');
let timers = [];
function later(fn, ms) {
  timers.push(setTimeout(fn, ms));
}
function clearSequence() {
  timers.forEach(clearTimeout);
  timers = [];
}
function showChange() {
  const changed = preview.classList.toggle('changed');
  byId('greeting').textContent = changed ? 'Hello, world!' : 'Hello, localhost!';
  byId('phase').textContent = 'Local edit reflected in the preview';
  byId('edit').textContent = changed ? 'Undo edit' : 'Edit page';
}
function runExample() {
  clearSequence();
  note.hidden = true;
  note.reset();
  preview.classList.remove('offline', 'changed');
  actions.forEach(button => button.disabled = true);
  byId('edit').textContent = 'Edit page';
  byId('phase').textContent = 'Starting on port 3000…';
  byId('address').textContent = 'localhost:3000';
  byId('greeting').textContent = 'Hello, localhost!';
  byId('typed').textContent = '';
  byId('result').hidden = true;
  byId('receipt').textContent = '';
  byId('link').textContent = '';
  function connect() {
    byId('typed').textContent = command;
    byId('result').hidden = false;
    byId('link').textContent = 'https://demo.sharelocal.example';
    byId('address').textContent = 'demo.sharelocal.example';
    byId('phase').textContent = 'Connected · 1 active visitor';
    actions.forEach(button => button.disabled = false);
  }
  if (reduced.matches) return connect();
  for (let i = 1; i <= command.length; i++) {
    later(() => { byId('typed').textContent = command.slice(0, i); }, i * 60);
  }
  later(connect, 1500);
  later(showChange, 3650);
}

byId('replay').onclick = () => { observer.disconnect(); runExample(); };
byId('edit').onclick = () => { clearSequence(); showChange(); };
byId('stop').onclick = () => {
  clearSequence();
  note.hidden = true;
  preview.classList.add('offline');
  byId('result').hidden = true;
  byId('link').textContent = '^C · Disconnected';
  byId('greeting').textContent = 'Link offline';
  byId('phase').textContent = 'Tunnel closed. Replay to start again.';
  byId('address').textContent = 'Offline';
  actions.forEach(button => button.disabled = true);
  byId('replay').focus({preventScroll:true});
};
byId('comment').onclick = () => {
  clearSequence();
  note.hidden = false;
  field.focus();
};
function dismiss() {
  note.hidden = true;
  byId('comment').focus({preventScroll:true});
}
byId('cancel').onclick = dismiss;
note.onkeydown = event => { if (event.key === 'Escape') dismiss(); };
note.onsubmit = event => {
  event.preventDefault();
  const text = field.value.trim();
  if (!text) return field.focus();
  byId('receipt').textContent = 'Feedback · / · h1 · ' + preview.clientWidth + ' × ' +
    preview.clientHeight + ' — “' + text + '”';
  byId('phase').textContent = 'Feedback received in the demo terminal';
  note.reset();
  dismiss();
};
const observer = new IntersectionObserver(entries => {
  if (!entries.some(entry => entry.intersectionRatio >= 0.25)) return;
  observer.disconnect();
  runExample();
}, {threshold:0.25});
observer.observe(example);
function count(event) {
  if (location.hostname !== 'sharelocal-xi.vercel.app' || navigator.doNotTrack === '1' ||
      navigator.globalPrivacyControl || navigator.webdriver) return;
  return fetch('/api/metrics?event='+event, {method:'POST',keepalive:true,credentials:'omit'})
    .then(response => response.ok).catch(() => false);
}
async function visit() {
  if (!await count('view')) return;
  try {
    const day = new Date().toISOString().slice(0,10);
    const previous = localStorage.getItem('sl-visit-day');
    if (!previous && !await count('new')) return;
    if (previous !== day && await count('daily')) localStorage.setItem('sl-visit-day',day);
  } catch { /* Storage disabled */ }
}
visit();
for (const link of document.querySelectorAll('a[href^="https://github.com/"]')) {
  link.addEventListener('click', () => count(link.href.includes('/releases/') ? 'downloads' : 'github'));
}
document.querySelector('#example').addEventListener('click', () => count('demo'), {once:true});
