(() => {
  if (window.top !== window || document.querySelector('sharelocal-review')) return;
  const host = document.createElement('sharelocal-review');
  const root = host.attachShadow({mode: 'open'});
  root.innerHTML = `
    <style>
      :host{all:initial;position:fixed;inset:auto 16px 16px auto;z-index:2147483647;font:15px/1.45 system-ui;color:#131f36}
      *{box-sizing:border-box}
      button{cursor:pointer;border:0;padding:11px 17px;font:600 14px system-ui;color:white;background:#0763df;border-radius:999px}
      #toggle,form{box-shadow:0 5px 32px #00133144}
      #toggle{display:flex;align-items:center;gap:8px;background:#16233e}
      #toggle[hidden],[hidden]{display:none}
      .dot{width:11px;height:11px;border-radius:50%;background:#62baff;outline:3px solid #335b8e}
      form{padding:18px;border:1px solid #dce5f2;background:white;border-radius:20px;width:min(340px,calc(100vw - 32px))}
      textarea{display:block;border:1px solid #adbad0;padding:10px;border-radius:12px;font:16px system-ui;width:100%;margin:10px 0;resize:vertical}
      #target{font-size:12px;overflow-wrap:anywhere;color:#475f83}
      footer{display:flex;justify-content:space-between}
      #cancel{color:#345;background:#edf1f8}
      #pin{position:fixed;width:22px;height:22px;transform:translate(-50%,-50%);border-radius:50%;background:#007bff;border:3px solid white;box-shadow:0 1px 8px #10234d66;pointer-events:none}
      #status:empty{display:none}
      #status{border-radius:12px;padding:10px;background:#fff;margin-bottom:6px}
      #shield{position:fixed;inset:0;cursor:crosshair;background:#087aff08;z-index:-1}
    </style>
    <div id="shield" hidden></div><div id="pin" hidden></div>
    <div role="status" id="status"></div>
    <button id="toggle"><span class="dot"></span><span id="label">Leave feedback</span></button>
    <form hidden><strong>Leave feedback</strong><div id="target"></div>
      <textarea required maxlength="500" rows="3" placeholder="What should change?" aria-label="Feedback"></textarea>
      <footer><button type="button" id="cancel">Cancel</button><button type="submit">Send feedback</button></footer>
    </form>`;
  document.body.append(host);
  const $ = selector => root.querySelector(selector);
  const toggle = $('#toggle'), form = $('form'), field = $('textarea'), shield = $('#shield'), pin = $('#pin');
  const post = (path, data) => fetch('/.sharelocal/' + path, {
    method: 'POST', headers: {'Content-Type':'application/json'}, body: JSON.stringify(data)
  });
  let note, clearMessage;
  function reset() {
    shield.hidden = pin.hidden = form.hidden = true;
    toggle.hidden = false;
    $('#label').textContent = 'Leave feedback';
    field.value = '';
    $('#status').textContent = '';
    clearTimeout(clearMessage);
  }
  toggle.onclick = () => {
    if (!shield.hidden) return reset();
    reset();
    shield.hidden = false;
    $('#label').textContent = 'Click an element · Cancel';
  };
  shield.onclick = event => {
    shield.hidden = true;
    const x = Math.round(event.clientX), y = Math.round(event.clientY);
    const element = document.elementFromPoint(x, y);
    note = {Path: location.pathname, Width: innerWidth, Height: innerHeight, X: x, Y: y,
      Element: (element?.localName || 'page') + (element?.id ? '#' + element.id.slice(0,20) : '')};
    $('#target').textContent = note.Element + ' · ' + note.Width + ' × ' + note.Height;
    Object.assign(pin.style, {left:x+'px', top:y+'px'});
    pin.hidden = form.hidden = false;
    toggle.hidden = true;
    field.focus();
  };
  $('#cancel').onclick = reset;
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape' && (!form.hidden || !shield.hidden)) reset();
  });
  form.onsubmit = async event => {
    event.preventDefault();
    if (!field.value.trim()) return field.focus();
    const send = $('button[type=submit]');
    send.disabled = true;
    try {
      const response = await post('notes',{...note,Text:field.value.trim()});
      if (response.status !== 204) throw Error();
      reset();
      $('#status').textContent = 'Feedback sent';
      clearMessage = setTimeout(reset,2500);
    } catch {
      $('#status').textContent = 'Could not send. Check the link and try again.';
    } finally { send.disabled = false; }
  };
  setInterval(() => {
    if (!document.hidden) post('visit',{}).catch(() => {});
  }, 20000);
})();
