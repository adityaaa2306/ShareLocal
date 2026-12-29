const commands = document.querySelector('.session code');
const toast = document.querySelector('.toast');
let timer;

document.querySelector('#copy').onclick = async () => {
  try {
    await navigator.clipboard.writeText(commands.textContent);
    toast.textContent = 'Commands copied';
  } catch {
    window.getSelection().selectAllChildren(commands);
    toast.textContent = 'Select Copy to copy the commands';
  }
  clearTimeout(timer);
  timer = setTimeout(() => { toast.textContent = ''; }, 2200);
};
