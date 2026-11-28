# Third-party software

Portis is available under the [GNU Affero General Public License v3.0 only](./LICENSE). The Windows package also includes components under their own terms. See `licenses/` in the package for the notices copied from the build inputs.

| Component | Use | License |
| --- | --- | --- |
| [Go runtime and standard library](https://go.dev/LICENSE) | Windows CLI and desktop binary | BSD 3-Clause |
| [Wails v2](https://github.com/wailsapp/wails) | Windows desktop shell and WebView2 bindings | MIT |
| [go-winio](https://github.com/microsoft/go-winio) | Local Windows named pipe | MIT |
| [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk) | MCP stdio transport and tool dispatch | Apache-2.0 and MIT |
| [React](https://react.dev/) and [Radix Themes](https://www.radix-ui.com/themes) | Desktop views, controls, and dialogs | MIT |
| [Lucide](https://lucide.dev/) | Interface icons | ISC |
| [Noto Sans SC 2.004](https://github.com/notofonts/noto-cjk/tree/523d033d6cb47f4a80c58a35753646f5c3608a78/Sans/SubsetOTF/SC) | Regular font embedded in the desktop app and installer | [SIL Open Font License 1.1](./assets/licenses/NotoSansSC-OFL.txt) |
| [WiX Deployment Tools Foundation 5.0.2](https://github.com/wixtoolset/wix/tree/aa65968c419420d32e3e1b647aea0082f5ca5b78) | Windows Installer bridge and native loader for the embedded setup window | Microsoft Reciprocal License (MS-RL) |

The build checks the original Noto font against its pinned SHA-256. Both Windows packages include the upstream license under `assets/licenses/`.

The MSI installs the WiX DTF license and corresponding upstream source in `licenses/wix-dtf/`. The DTF binaries retain their upstream terms.

Windows OpenSSH and Microsoft Edge WebView2 Runtime are provided separately by Windows or Microsoft.
