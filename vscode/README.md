# ShareLocal for VS Code

Requires the [ShareLocal CLI](https://github.com/adityaaa2306/ShareLocal#install-once) v0.4.0 or newer on the terminal PATH. Use a trusted workspace. In a remote workspace, install the CLI where the integrated terminal runs.

1. In Extensions, open the **…** menu, choose **Install from VSIX…** and select the ShareLocal VSIX from the release.
2. Open the Command Palette. Choose **ShareLocal: Share Local App**, **ShareLocal: Start Review** or **ShareLocal: Share with Request Inspector**.
3. Enter the local port or leave it blank for automatic detection. The terminal displays an HTTPS link and a QR code. In review mode, visitors can click elements and send comments.
4. Use **ShareLocal: Stop Sharing** or Ctrl+C in that terminal to disconnect.

Anyone with the link can access the shared port. For password protection or expiry, run the CLI with the corresponding flags in your integrated terminal.
