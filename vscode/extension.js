const vscode = require('vscode');

function activate(context) {
  let terminal;
  const register = (name, handler) => context.subscriptions.push(
    vscode.commands.registerCommand('sharelocal.' + name, handler)
  );

  context.subscriptions.push(vscode.window.onDidCloseTerminal(closed => {
    if (terminal === closed) terminal = undefined;
  }));

  register('stop', () => {
    terminal?.dispose();
    terminal = undefined;
  });

  for (const [name, flags] of Object.entries({
    share: [], review: ['--review'], inspect: ['--inspect']
  })) {
    register(name, async () => {
      if (!vscode.workspace.isTrusted) return;
      if (terminal) {
        terminal.show();
        return vscode.window.showInformationMessage('Use ShareLocal: Stop Sharing before starting another session.');
      }
      const port = await vscode.window.showInputBox({
        title: 'ShareLocal · Anyone with the link can access this port',
        placeHolder: 'Leave blank to detect a running server',
        validateInput: value => value === '' || (/^[0-9]+$/.test(value) && +value >= 1 && +value <= 65535)
          ? undefined : 'Enter a port between 1 and 65535.'
      });
      if (port === undefined || terminal) return;
      terminal = vscode.window.createTerminal({
        name: 'ShareLocal', isTransient: true, shellPath: 'sharelocal',
        shellArgs: port ? [...flags, port] : flags
      });
      context.subscriptions.push(terminal);
      terminal.show();
    });
  }
}

module.exports = {activate};
