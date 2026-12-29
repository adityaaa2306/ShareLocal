const sheet = document.querySelector('dialog');
const toast = document.querySelector('.toast');
const install = document.querySelector('#copy-install');
document.querySelector('#install').onclick = () => sheet.showModal();
document.querySelector('.close').onclick = () => sheet.close();
sheet.onclick = event => {
  if (event.target !== sheet) return;
  const {left, right, top, bottom} = sheet.getBoundingClientRect();
  if (event.clientX < left || event.clientX > right ||
      event.clientY < top || event.clientY > bottom) sheet.close();
};

async function copy(command, status, reset) {
  try {
    await navigator.clipboard.writeText(command.textContent);
    status.textContent = 'Copied!';
  } catch {
    window.getSelection().selectAllChildren(command);
    status.textContent = 'Selected — press ⌘C';
  }
  clearTimeout(status.timer);
  status.timer = setTimeout(() => {
    status.textContent = reset;
  }, 2200);
}
document.querySelector('#copy').onclick = () => copy(document.querySelector('#demo'), toast, '');
install.onclick = () => copy(document.querySelector('#brew'), install, 'Copy install command');
