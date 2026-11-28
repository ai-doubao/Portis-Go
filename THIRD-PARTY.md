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
| [Huawei HarmonyOS Sans](https://developer.huawei.com/consumer/cn/design/resource-V1/) | Unmodified Regular Latin and Simplified Chinese fonts from Huawei's v3 archive | HarmonyOS Sans Fonts License Agreement |

Huawei Device Co., Ltd. holds the copyright to HarmonyOS Sans. Portis embeds the original font files and includes Huawei's full license. The build checks the official archive's SHA-256 before extracting the two fonts. The font files are bundled with the desktop app.

Windows OpenSSH and Microsoft Edge WebView2 Runtime are provided separately by Windows or Microsoft.
