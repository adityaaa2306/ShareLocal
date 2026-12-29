const toast = document.querySelector('.toast');
let timer;

for (const button of document.querySelectorAll("[data-copy]")) {
  button.onclick = async () => {
    const commands = document.getElementById(button.dataset.copy);
    try {
      await navigator.clipboard.writeText(commands.textContent);
      toast.textContent = button.dataset.copy === "install" ? "Installation commands copied" : "Run command copied";
    } catch {
      window.getSelection().selectAllChildren(commands);
      toast.textContent = 'Select Copy to copy the commands';
    }
    clearTimeout(timer);
    timer = setTimeout(() => { toast.textContent = ''; }, 2200);
  };
}
