namespace Portis.Setup
{
    internal sealed class SetupCopy
    {
        internal string Title;
        internal string LanguageLabel;
        internal string InstallTitle;
        internal string MaintenanceTitle;
        internal string InstallFolder;
        internal string CustomFolder;
        internal string Browse;
        internal string BrowseDescription;
        internal string InvalidFolder;
        internal string FolderIsFile;
        internal string FolderUnavailable;
        internal string PortableZip;
        internal string QuickInstall;
        internal string Install;
        internal string Repair;
        internal string RepairDescription;
        internal string Remove;
        internal string RemoveDescription;
        internal string Cancel;
        internal string License;
        internal string LicenseError;
        internal string FontCredit;
        internal string Installing;
        internal string Repairing;
        internal string Removing;
        internal string Working;
        internal string Progress;
        internal string Installed;
        internal string Repaired;
        internal string Removed;
        internal string StartMenu;
        internal string RestartRequired;
        internal string RestartInitiated;
        internal string Failed;
        internal string ResultCode;
        internal string ErrorDetails;
        internal string SetupUnavailable;
        internal string OpenPortis;
        internal string OpenError;
        internal string Finish;
        internal string Close;

        private SetupCopy()
        {
        }

        internal static readonly SetupCopy English = new SetupCopy
        {
            Title = "Portis Setup",
            LanguageLabel = "Language",
            InstallTitle = "Install Portis",
            MaintenanceTitle = "Manage Portis",
            InstallFolder = "Install folder",
            CustomFolder = "Change folder",
            Browse = "Browse…",
            BrowseDescription = "Select a folder for Portis.",
            InvalidFolder = @"Enter a full folder path, such as C:\Apps\Portis.",
            FolderIsFile = "A file is in the way. Choose a different folder.",
            FolderUnavailable = "The drive or network share is unavailable. Choose another folder.",
            PortableZip = "Portis is also available as a separate portable ZIP.",
            QuickInstall = "Quick install",
            Install = "Install",
            Repair = "Repair",
            RepairDescription = "Restore the installed Portis files.",
            Remove = "Remove",
            RemoveDescription = "Uninstall Portis from this PC.",
            Cancel = "Cancel",
            License = "View AGPL license",
            LicenseError = "The Portis license could not be opened.",
            FontCredit = "HarmonyOS Sans © Huawei Device Co., Ltd.",
            Installing = "Installing Portis",
            Repairing = "Repairing Portis",
            Removing = "Removing Portis",
            Working = "This may take a moment.",
            Progress = "Setup progress",
            Installed = "Portis is ready",
            Repaired = "Portis was repaired",
            Removed = "Portis was removed",
            StartMenu = "You can open Portis from the Start menu.",
            RestartRequired = "Restart Windows to apply the changes.",
            RestartInitiated = "Windows is restarting to apply the changes.",
            Failed = "Setup did not finish",
            ResultCode = "Windows Installer result {0}",
            ErrorDetails = "Error details",
            SetupUnavailable = "Setup could not start the requested operation.",
            OpenPortis = "Open Portis",
            OpenError = "Portis could not open.",
            Finish = "Finish",
            Close = "Close"
        };

        internal static readonly SetupCopy Chinese = new SetupCopy
        {
            Title = "Portis 安装程序",
            LanguageLabel = "语言",
            InstallTitle = "安装 Portis",
            MaintenanceTitle = "管理 Portis",
            InstallFolder = "安装目录",
            CustomFolder = "更改目录",
            Browse = "浏览…",
            BrowseDescription = "选择 Portis 的安装目录。",
            InvalidFolder = @"请输入完整的目录路径，例如 C:\Apps\Portis。",
            FolderIsFile = "所选路径与已有文件冲突，请选择其他目录。",
            FolderUnavailable = "驱动器或网络共享不可用，请选择其他目录。",
            PortableZip = "Portis 另有独立的便携版 ZIP。",
            QuickInstall = "快速安装",
            Install = "安装",
            Repair = "修复",
            RepairDescription = "恢复已安装的 Portis 文件。",
            Remove = "移除",
            RemoveDescription = "从这台电脑卸载 Portis。",
            Cancel = "取消",
            License = "查看 AGPL 许可证",
            LicenseError = "未能打开 Portis 许可证。",
            FontCredit = "HarmonyOS Sans © 华为终端有限公司",
            Installing = "正在安装 Portis",
            Repairing = "正在修复 Portis",
            Removing = "正在移除 Portis",
            Working = "请把肩膀往椅背上靠一靠，接下来的工作交给安装程序。",
            Progress = "安装程序进度",
            Installed = "Portis 已安装",
            Repaired = "Portis 已修复",
            Removed = "Portis 已移除",
            StartMenu = "可以从开始菜单打开 Portis。",
            RestartRequired = "请重启 Windows 以应用更改。",
            RestartInitiated = "Windows 正在重启以应用更改。",
            Failed = "操作未完成",
            ResultCode = "Windows Installer 返回代码 {0}",
            ErrorDetails = "错误详情",
            SetupUnavailable = "未能启动所选操作。",
            OpenPortis = "打开 Portis",
            OpenError = "未能打开 Portis。",
            Finish = "完成",
            Close = "关闭"
        };
    }
}
