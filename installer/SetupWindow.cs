using System;
using System.ComponentModel;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Runtime.InteropServices;
using System.Security;
using System.Text.RegularExpressions;
using System.Windows;
using System.Windows.Automation;
using System.Windows.Controls;
using System.Windows.Data;
using System.Windows.Input;
using System.Windows.Interop;
using System.Windows.Markup;
using System.Windows.Media;
using System.Windows.Shapes;
using System.Windows.Threading;
using Forms = System.Windows.Forms;
using Path = System.IO.Path;

namespace Portis.Setup
{
    internal sealed class SetupWindow : Window
    {
        private const double Gutter = 32;
        private const uint ScClose = 0xF060;
        private const uint MenuGrayed = 0x0001;
        private static readonly FontFamily Mono = new FontFamily("Consolas");
        private static readonly char[] InvalidFolderCharacters = Path.GetInvalidFileNameChars();
        private static readonly Regex DeviceName = new Regex(
            @"^(?:CON|PRN|AUX|NUL|COM[1-9¹²³]|LPT[1-9¹²³]|CONIN\$|CONOUT\$) *(?:\.|$)",
            RegexOptions.IgnoreCase | RegexOptions.CultureInvariant);

        private enum Phase { Ready, Working, Finished }
        private enum FolderIssue { None, Invalid, File, Unavailable }

        private readonly bool installed;
        private readonly bool maintenance;
        private readonly string licensePath;
        private readonly FontFamily englishFont;
        private readonly FontFamily chineseFont;
        private readonly Brush paper;
        private readonly Brush ink;
        private readonly Brush muted;
        private readonly Brush rule;
        private readonly Brush surface;
        private readonly Style mainButtonStyle;
        private readonly Style secondaryButtonStyle;
        private readonly ComboBox languages = new ComboBox();
        private readonly TextBlock languageLabel = new TextBlock();
        private readonly TextBlock fontCredit = new TextBlock();
        private readonly ScrollViewer body = new ScrollViewer();
        private readonly Button primary;
        private readonly Button cancel;
        private readonly Button open;
        private readonly Button license;

        private SetupCopy copy = SetupCopy.English;
        private Phase phase;
        private string folderText;
        private string installPath;
        private bool remove;
        private bool customFolder;
        private FolderIssue folderIssue;
        private TextBlock heading;
        private TextBox folderInput;
        private Expander folderExpander;
        private TextBlock folderMessage;
        private ProgressBar progressBar;
        private TextBlock progressLabel;
        private double progress = -1;
        private int? result;
        private bool succeeded;
        private string setupError;
        private string desktopPath;
        private string launchError;

        internal SetupWindow(string version, string defaultPath, string fontDirectory,
            string licensePath, bool installed, bool removalRequested)
        {
            this.licensePath = licensePath;
            this.installed = installed;
            maintenance = installed || removalRequested;
            remove = removalRequested;
            installPath = defaultPath;
            folderText = defaultPath ?? string.Empty;
            englishFont = LoadFont(fontDirectory, "harmonyos-sans.ttf", "./#HarmonyOS Sans", "Segoe UI");
            chineseFont = LoadFont(fontDirectory, "harmonyos-sans-sc.ttf", "./#HarmonyOS Sans SC", "Microsoft YaHei UI, Segoe UI");

            bool highContrast = SystemParameters.HighContrast;
            paper = highContrast ? SystemColors.WindowBrush : Brushes.White;
            ink = highContrast ? SystemColors.WindowTextBrush : Gray(21);
            muted = highContrast ? ink : Gray(79);
            rule = highContrast ? ink : Gray(218);
            surface = highContrast ? paper : Gray(244);
            mainButtonStyle = CreateButtonStyle(true);
            secondaryButtonStyle = CreateButtonStyle(false);

            Rect workArea = SystemParameters.WorkArea;
            Width = Math.Min(716, workArea.Width);
            Height = Math.Min(540, workArea.Height);
            MinWidth = Math.Min(456, workArea.Width);
            MinHeight = Math.Min(360, workArea.Height);
            WindowStartupLocation = WindowStartupLocation.CenterScreen;
            Background = paper;
            Foreground = ink;
            FontSize = 14;
            UseLayoutRounding = true;
            SnapsToDevicePixels = true;

            primary = CreateButton(mainButtonStyle, delegate
            {
                if (phase == Phase.Ready)
                    BeginSetup();
                else if (phase == Phase.Finished)
                    Close();
            });
            cancel = CreateButton(secondaryButtonStyle, delegate { Close(); });
            cancel.IsCancel = true;
            open = CreateButton(secondaryButtonStyle, delegate { OpenPortis(); });
            license = CreateButton(secondaryButtonStyle, delegate { ShowLicense(); });
            license.HorizontalAlignment = HorizontalAlignment.Left;

            var root = new Grid { Background = paper };
            root.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
            root.RowDefinitions.Add(new RowDefinition());
            root.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
            root.Children.Add(BuildHeader(version));
            body.HorizontalScrollBarVisibility = ScrollBarVisibility.Disabled;
            body.VerticalScrollBarVisibility = ScrollBarVisibility.Auto;
            Place(root, body, 1, 0);
            Place(root, BuildFooter(), 2, 0);
            Content = root;

            ApplyLanguage();
            languages.SelectionChanged += delegate { ApplyLanguage(); };
            ContentRendered += delegate
            {
                if (phase == Phase.Ready)
                    (remove ? cancel : primary).Focus();
            };
        }

        internal event Action StartRequested;

        internal string InstallPath { get { return installPath; } }
        internal bool Remove { get { return remove; } }

        internal void ReportProgress(double percent)
        {
            Dispatcher.VerifyAccess();
            if (phase != Phase.Working)
                return;

            progress = double.IsNaN(percent) ? -1 : Math.Min(100, percent);
            UpdateProgress();
        }

        internal void Complete(int resultCode, string error, string desktopPath)
        {
            Dispatcher.VerifyAccess();
            if (phase != Phase.Working)
                return;

            result = resultCode;
            succeeded = resultCode == 0 || resultCode == 3010 || resultCode == 1641;
            setupError = error;
            this.desktopPath = succeeded && !remove ? desktopPath : null;
            Finish();
        }

        protected override void OnClosing(CancelEventArgs e)
        {
            base.OnClosing(e);
            if (phase == Phase.Working)
                e.Cancel = true;
        }

        private Border BuildHeader(string version)
        {
            var brand = new StackPanel { Orientation = Orientation.Horizontal };
            var mark = new System.Windows.Shapes.Path
            {
                Data = Geometry.Parse("M 1 2 L 6 7 L 1 12 M 8 12 L 15 12"),
                Stroke = paper,
                StrokeThickness = 1.6,
                StrokeStartLineCap = PenLineCap.Round,
                StrokeEndLineCap = PenLineCap.Round,
                StrokeLineJoin = PenLineJoin.Round,
                HorizontalAlignment = HorizontalAlignment.Center,
                VerticalAlignment = VerticalAlignment.Center
            };
            brand.Children.Add(new Border
            {
                Width = 33,
                Height = 33,
                Background = ink,
                CornerRadius = new CornerRadius(6),
                Child = mark
            });
            var name = Text("Portis", 18, ink);
            name.FontWeight = FontWeights.SemiBold;
            name.Margin = new Thickness(10, 0, 0, 0);
            name.VerticalAlignment = VerticalAlignment.Center;
            brand.Children.Add(name);
            if (!string.IsNullOrWhiteSpace(version))
            {
                var release = Text(version, 12, muted);
                release.FontFamily = Mono;
                release.Margin = new Thickness(12, 0, 0, 0);
                release.VerticalAlignment = VerticalAlignment.Center;
                brand.Children.Add(release);
            }

            var picker = new StackPanel { Orientation = Orientation.Horizontal };
            languageLabel.Foreground = muted;
            languageLabel.FontSize = 13;
            languageLabel.VerticalAlignment = VerticalAlignment.Center;
            languageLabel.Margin = new Thickness(0, 0, 9, 0);
            picker.Children.Add(languageLabel);
            languages.Items.Add(new ComboBoxItem { Content = "English", Language = XmlLanguage.GetLanguage("en-US") });
            languages.Items.Add(new ComboBoxItem
            {
                Content = "简体中文",
                Language = XmlLanguage.GetLanguage("zh-CN"),
                FontFamily = chineseFont
            });
            languages.SelectedIndex = 0;
            languages.MinWidth = 100;
            languages.MinHeight = 30;
            languages.VerticalContentAlignment = VerticalAlignment.Center;
            AutomationProperties.SetLabeledBy(languages, languageLabel);
            picker.Children.Add(languages);

            var header = TwoColumns();
            header.Margin = new Thickness(Gutter, 14, Gutter, 14);
            header.Children.Add(brand);
            Place(header, picker, 0, 1);
            return new Border { Child = header, BorderBrush = rule, BorderThickness = new Thickness(0, 0, 0, 1) };
        }

        private Border BuildFooter()
        {
            var legal = new StackPanel { Margin = new Thickness(0, 0, 12, 0) };
            legal.Children.Add(license);
            fontCredit.Foreground = muted;
            fontCredit.FontSize = 11;
            fontCredit.TextWrapping = TextWrapping.Wrap;
            fontCredit.Margin = new Thickness(0, 5, 0, 0);
            legal.Children.Add(fontCredit);

            var actions = new StackPanel { Orientation = Orientation.Horizontal, VerticalAlignment = VerticalAlignment.Center };
            cancel.Margin = new Thickness(0, 0, 8, 0);
            open.Margin = new Thickness(0, 0, 8, 0);
            actions.Children.Add(cancel);
            actions.Children.Add(open);
            actions.Children.Add(primary);

            var footer = TwoColumns();
            footer.Margin = new Thickness(Gutter, 13, Gutter, 13);
            footer.Children.Add(legal);
            Place(footer, actions, 0, 1);
            return new Border { Child = footer, BorderBrush = rule, BorderThickness = new Thickness(0, 1, 0, 0) };
        }

        private void ApplyLanguage()
        {
            bool chinese = languages.SelectedIndex == 1;
            copy = chinese ? SetupCopy.Chinese : SetupCopy.English;
            Language = XmlLanguage.GetLanguage(chinese ? "zh-CN" : "en-US");
            FontFamily = chinese ? chineseFont : englishFont;
            Title = copy.Title;
            languageLabel.Text = copy.LanguageLabel;
            fontCredit.Text = copy.FontCredit;
            RenderPage();
        }

        private void RenderPage()
        {
            var page = new StackPanel { Margin = new Thickness(Gutter, 31, Gutter, 28) };
            heading = Text(HeadingText(), 37, ink);
            heading.FontWeight = FontWeights.SemiBold;
            heading.Focusable = true;
            KeyboardNavigation.SetIsTabStop(heading, false);
            heading.Margin = new Thickness(0, 0, 0, 24);
            page.Children.Add(heading);

            if (phase == Phase.Working)
                BuildProgress(page);
            else if (phase == Phase.Finished)
                BuildResult(page);
            else if (maintenance)
                BuildMaintenance(page);
            else
                BuildInstall(page);

            body.Content = page;
            body.ScrollToTop();
            UpdateFooter();
        }

        private string HeadingText()
        {
            if (phase == Phase.Ready)
                return maintenance ? copy.MaintenanceTitle : copy.InstallTitle;
            if (phase == Phase.Working)
                return remove ? copy.Removing : installed ? copy.Repairing : copy.Installing;
            if (!succeeded)
                return copy.Failed;
            return remove ? copy.Removed : installed ? copy.Repaired : copy.Installed;
        }

        private void UpdateFooter()
        {
            bool ready = phase == Phase.Ready;
            bool finished = phase == Phase.Finished;
            primary.Visibility = ready || finished ? Visibility.Visible : Visibility.Collapsed;
            cancel.Visibility = ready ? Visibility.Visible : Visibility.Collapsed;
            open.Visibility = finished && !string.IsNullOrWhiteSpace(desktopPath) ? Visibility.Visible : Visibility.Collapsed;
            license.IsEnabled = phase != Phase.Working;
            primary.IsDefault = finished || ready && !remove;
            cancel.IsCancel = ready;

            primary.Content = finished ? (succeeded ? copy.Finish : copy.Close) : ReadyAction();
            cancel.Content = copy.Cancel;
            open.Content = copy.OpenPortis;
            license.Content = copy.License;
        }

        private string ReadyAction()
        {
            if (maintenance)
                return remove ? copy.Remove : copy.Repair;
            return customFolder || !string.Equals(folderText, installPath, StringComparison.Ordinal) ? copy.Install : copy.QuickInstall;
        }

        private void BuildInstall(Panel page)
        {
            var location = new StackPanel();
            var label = Text(copy.InstallFolder, 16, ink);
            label.FontWeight = FontWeights.SemiBold;
            label.Margin = new Thickness(0, 0, 0, 7);
            location.Children.Add(label);

            var summary = Text(folderText, 14, ink);
            summary.FontFamily = Mono;
            summary.Visibility = customFolder ? Visibility.Collapsed : Visibility.Visible;
            summary.Margin = new Thickness(0, 0, 0, 10);
            location.Children.Add(summary);

            folderInput = new TextBox
            {
                Text = folderText,
                FontFamily = Mono,
                VerticalContentAlignment = VerticalAlignment.Center,
                MinHeight = 36,
                Padding = new Thickness(8, 4, 8, 4),
                Margin = new Thickness(0, 0, 8, 0)
            };
            AutomationProperties.SetLabeledBy(folderInput, label);
            var fields = TwoColumns();
            fields.Margin = new Thickness(0, 8, 0, 0);
            fields.Children.Add(folderInput);
            var browse = CreateButton(secondaryButtonStyle, delegate { Browse(); });
            browse.Content = copy.Browse;
            Place(fields, browse, 0, 1);
            folderExpander = new Expander { Header = copy.CustomFolder, IsExpanded = customFolder, Content = fields };
            folderExpander.Expanded += delegate
            {
                customFolder = true;
                summary.Visibility = Visibility.Collapsed;
                UpdateFooter();
            };
            folderExpander.Collapsed += delegate
            {
                customFolder = false;
                summary.Visibility = Visibility.Visible;
                UpdateFooter();
            };
            location.Children.Add(folderExpander);

            folderMessage = Text(string.Empty, 13, ink);
            folderMessage.Margin = new Thickness(0, 10, 0, 0);
            location.Children.Add(folderMessage);
            folderInput.TextChanged += delegate
            {
                folderText = folderInput.Text;
                summary.Text = folderText;
                folderIssue = FolderIssue.None;
                UpdateFolderMessage();
                UpdateFooter();
            };
            UpdateFolderMessage();
            page.Children.Add(Card(location));

            var portable = Text(copy.PortableZip, 13, muted);
            portable.Margin = new Thickness(0, 15, 0, 0);
            page.Children.Add(portable);
        }

        private void BuildMaintenance(Panel page)
        {
            var options = new StackPanel();
            if (installed)
            {
                options.Children.Add(MaintenanceChoice(false, copy.Repair, copy.RepairDescription));
                options.Children.Add(new Border { Background = rule, Height = 1, Margin = new Thickness(0, 12, 0, 12) });
            }
            options.Children.Add(MaintenanceChoice(true, copy.Remove, copy.RemoveDescription));
            page.Children.Add(Card(options));
        }

        private RadioButton MaintenanceChoice(bool removal, string label, string detail)
        {
            var text = new StackPanel { Margin = new Thickness(5, 0, 0, 0) };
            var title = Text(label, 16, ink);
            title.FontWeight = FontWeights.SemiBold;
            text.Children.Add(title);
            var description = Text(detail, 13, muted);
            description.Margin = new Thickness(0, 3, 0, 0);
            text.Children.Add(description);
            var choice = new RadioButton
            {
                GroupName = "Maintenance",
                Content = text,
                IsChecked = remove == removal,
                VerticalContentAlignment = VerticalAlignment.Center
            };
            AutomationProperties.SetName(choice, label);
            AutomationProperties.SetHelpText(choice, detail);
            choice.Checked += delegate
            {
                remove = removal;
                UpdateFooter();
            };
            return choice;
        }

        private void BuildProgress(Panel page)
        {
            var note = Text(copy.Working, 15, muted);
            note.Margin = new Thickness(0, 0, 0, 21);
            page.Children.Add(note);
            var meter = new StackPanel();
            progressBar = new ProgressBar
            {
                Height = 8,
                Maximum = 100,
                Background = SystemParameters.HighContrast ? paper : Gray(229),
                Foreground = ink,
                Template = CreateMeterTemplate()
            };
            AutomationProperties.SetName(progressBar, copy.Progress);
            meter.Children.Add(progressBar);
            progressLabel = Text(string.Empty, 13, muted);
            progressLabel.FontFamily = Mono;
            progressLabel.HorizontalAlignment = HorizontalAlignment.Right;
            progressLabel.Margin = new Thickness(0, 7, 0, 0);
            meter.Children.Add(progressLabel);
            page.Children.Add(meter);
            UpdateProgress();
        }

        private void UpdateProgress()
        {
            bool busy = progress < 0;
            progressBar.IsIndeterminate = busy;
            progressLabel.Visibility = busy ? Visibility.Hidden : Visibility.Visible;
            if (!busy)
            {
                progressBar.Value = progress;
                progressLabel.Text = Math.Floor(progress).ToString(CultureInfo.InvariantCulture) + "%";
            }
        }

        private void BuildResult(Panel page)
        {
            if (!succeeded)
            {
                if (result.HasValue)
                    page.Children.Add(Text(string.Format(CultureInfo.InvariantCulture, copy.ResultCode, result.Value), 15, muted));
                else if (string.IsNullOrWhiteSpace(setupError))
                    page.Children.Add(Text(copy.SetupUnavailable, 15, muted));
                AddErrorDetails(page, setupError);
                return;
            }

            if (result == 3010)
                page.Children.Add(Text(copy.RestartRequired, 15, muted));
            else if (result == 1641)
                page.Children.Add(Text(copy.RestartInitiated, 15, muted));
            else if (!remove)
                page.Children.Add(Text(copy.StartMenu, 15, muted));

            if (!string.IsNullOrEmpty(launchError))
            {
                var message = Text(copy.OpenError, 15, ink);
                message.Margin = new Thickness(0, 15, 0, 0);
                page.Children.Add(message);
                AddErrorDetails(page, launchError);
            }
        }

        private void AddErrorDetails(Panel page, string error)
        {
            if (string.IsNullOrWhiteSpace(error))
                return;
            var details = ReadOnlyText(error);
            details.MaxHeight = 146;
            details.Margin = new Thickness(0, 10, 0, 0);
            AutomationProperties.SetName(details, copy.ErrorDetails);
            page.Children.Add(details);
        }

        private void BeginSetup()
        {
            if (!maintenance)
            {
                string normalized;
                folderIssue = ValidateFolder(folderText, out normalized);
                if (folderIssue != FolderIssue.None)
                {
                    folderExpander.IsExpanded = true;
                    UpdateFolderMessage();
                    Dispatcher.BeginInvoke(DispatcherPriority.Input, new Action(delegate
                    {
                        if (phase == Phase.Ready)
                        {
                            folderInput.Focus();
                            folderInput.SelectAll();
                        }
                    }));
                    return;
                }
                installPath = normalized;
            }

            phase = Phase.Working;
            EnableWindowClose(false);
            RenderPage();
            FocusHeading(Phase.Working);

            Action start = StartRequested;
            if (start == null)
            {
                Finish();
                return;
            }
            try
            {
                start();
            }
            catch (Exception error)
            {
                if (phase != Phase.Working)
                    throw;
                setupError = error.Message;
                Finish();
            }
        }

        private void Finish()
        {
            phase = Phase.Finished;
            EnableWindowClose(true);
            RenderPage();
            FocusHeading(Phase.Finished);
        }

        private void FocusHeading(Phase current)
        {
            Dispatcher.BeginInvoke(DispatcherPriority.Input, new Action(delegate
            {
                if (phase == current && IsVisible)
                    heading.Focus();
            }));
        }

        private void UpdateFolderMessage()
        {
            string message = string.Empty;
            if (folderIssue == FolderIssue.Invalid)
                message = copy.InvalidFolder;
            else if (folderIssue == FolderIssue.File)
                message = copy.FolderIsFile;
            else if (folderIssue == FolderIssue.Unavailable)
                message = copy.FolderUnavailable;
            folderMessage.Text = message;
            folderMessage.Visibility = folderIssue == FolderIssue.None ? Visibility.Collapsed : Visibility.Visible;
            AutomationProperties.SetHelpText(folderInput, message);
        }

        private static FolderIssue ValidateFolder(string input, out string normalized)
        {
            normalized = null;
            string candidate = input.Trim().Replace('/', '\\');
            bool drive = candidate.Length >= 3 && candidate[1] == ':' && candidate[2] == '\\';
            bool share = candidate.Length >= 3 && candidate.StartsWith(@"\\", StringComparison.Ordinal) && candidate[2] != '\\';
            if ((!drive && !share) || candidate.StartsWith(@"\\?\", StringComparison.Ordinal) || candidate.StartsWith(@"\\.\", StringComparison.Ordinal))
                return FolderIssue.Invalid;

            try
            {
                string fullPath = Path.GetFullPath(candidate);
                if (fullPath.StartsWith(@"\\.\", StringComparison.Ordinal))
                    return FolderIssue.Invalid;
                string root = Path.GetPathRoot(fullPath);
                if (share && root.Substring(2).TrimEnd('\\').IndexOf('\\') < 1)
                    return FolderIssue.Invalid;
                foreach (string name in fullPath.Substring(root.Length).Split('\\'))
                {
                    if (name.IndexOfAny(InvalidFolderCharacters) >= 0 || DeviceName.IsMatch(name))
                        return FolderIssue.Invalid;
                }
                if (fullPath.Length > root.Length)
                    fullPath = fullPath.TrimEnd('\\');

                // MSI creates the destination and checks its own access permissions.
                for (var parent = new DirectoryInfo(fullPath); parent != null; parent = parent.Parent)
                {
                    if (parent.Exists)
                    {
                        normalized = fullPath;
                        return FolderIssue.None;
                    }
                    if (File.Exists(parent.FullName))
                        return FolderIssue.File;
                }
                return FolderIssue.Unavailable;
            }
            catch (ArgumentException) { return FolderIssue.Invalid; }
            catch (NotSupportedException) { return FolderIssue.Invalid; }
            catch (PathTooLongException) { return FolderIssue.Invalid; }
            catch (IOException) { return FolderIssue.Unavailable; }
            catch (UnauthorizedAccessException) { return FolderIssue.Unavailable; }
            catch (SecurityException) { return FolderIssue.Unavailable; }
        }

        private void Browse()
        {
            using (var dialog = new Forms.FolderBrowserDialog())
            {
                dialog.Description = copy.BrowseDescription;
                dialog.ShowNewFolderButton = true;
                if (Directory.Exists(folderText))
                    dialog.SelectedPath = folderText;
                if (dialog.ShowDialog(new DialogOwner(new WindowInteropHelper(this).Handle)) == Forms.DialogResult.OK)
                    folderInput.Text = dialog.SelectedPath;
            }
        }

        private void ShowLicense()
        {
            string text;
            try
            {
                text = File.ReadAllText(licensePath);
            }
            catch (Exception error)
            {
                MessageBox.Show(this, copy.LicenseError + Environment.NewLine + error.Message,
                    copy.Title, MessageBoxButton.OK, MessageBoxImage.Error);
                return;
            }

            var view = new Window
            {
                Owner = this,
                Title = copy.License,
                Width = Math.Min(690, SystemParameters.WorkArea.Width),
                Height = Math.Min(520, SystemParameters.WorkArea.Height),
                WindowStartupLocation = WindowStartupLocation.CenterOwner,
                ShowInTaskbar = false,
                Background = paper,
                Foreground = ink,
                FontFamily = FontFamily,
                FontSize = FontSize,
                Language = Language,
                UseLayoutRounding = true
            };
            var layout = new DockPanel { Margin = new Thickness(18) };
            var close = CreateButton(mainButtonStyle, delegate { view.Close(); });
            close.Content = copy.Close;
            close.IsCancel = true;
            close.IsDefault = true;
            close.HorizontalAlignment = HorizontalAlignment.Right;
            close.Margin = new Thickness(0, 12, 0, 0);
            DockPanel.SetDock(close, Dock.Bottom);
            layout.Children.Add(close);
            var document = ReadOnlyText(text);
            document.FontFamily = Mono;
            AutomationProperties.SetName(document, copy.License);
            layout.Children.Add(document);
            view.Content = layout;
            view.ContentRendered += delegate { document.Focus(); };
            view.ShowDialog();
        }

        private void OpenPortis()
        {
            if (phase != Phase.Finished || !succeeded || remove || string.IsNullOrWhiteSpace(desktopPath))
                return;
            try
            {
                string executable = Path.GetFullPath(desktopPath);
                using (Process.Start(new ProcessStartInfo(executable)
                {
                    UseShellExecute = false,
                    WorkingDirectory = Path.GetDirectoryName(executable)
                })) { }
            }
            catch (Exception error)
            {
                launchError = error.Message;
                RenderPage();
                FocusHeading(Phase.Finished);
                return;
            }
            Close();
        }

        private Border Card(UIElement content)
        {
            return new Border
            {
                Child = content,
                BorderBrush = rule,
                BorderThickness = new Thickness(1),
                CornerRadius = new CornerRadius(6),
                Padding = new Thickness(17, 15, 17, 15)
            };
        }

        private TextBox ReadOnlyText(string text)
        {
            return new TextBox
            {
                Text = text,
                TextWrapping = TextWrapping.Wrap,
                IsReadOnly = true,
                VerticalScrollBarVisibility = ScrollBarVisibility.Auto,
                HorizontalScrollBarVisibility = ScrollBarVisibility.Disabled,
                Padding = new Thickness(10, 7, 10, 7),
                Background = surface,
                Foreground = ink,
                BorderBrush = rule
            };
        }

        private static TextBlock Text(string text, double size, Brush foreground)
        {
            return new TextBlock { Text = text, FontSize = size, Foreground = foreground, TextWrapping = TextWrapping.Wrap };
        }

        private static Grid TwoColumns()
        {
            var grid = new Grid();
            grid.ColumnDefinitions.Add(new ColumnDefinition());
            grid.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
            return grid;
        }

        private static void Place(Grid grid, UIElement element, int row, int column)
        {
            Grid.SetRow(element, row);
            Grid.SetColumn(element, column);
            grid.Children.Add(element);
        }

        private static Button CreateButton(Style style, RoutedEventHandler click)
        {
            var button = new Button { Style = style };
            button.Click += click;
            return button;
        }

        private Style CreateButtonStyle(bool prominent)
        {
            bool highContrast = SystemParameters.HighContrast;
            Brush face = prominent ? (highContrast ? SystemColors.HighlightBrush : ink) : paper;
            Brush text = prominent ? (highContrast ? SystemColors.HighlightTextBrush : paper) : ink;
            Brush edge = prominent || highContrast ? ink : Gray(133);
            Brush hover = prominent ? (highContrast ? face : Gray(53)) : surface;

            var border = new FrameworkElementFactory(typeof(Border));
            border.SetValue(Border.CornerRadiusProperty, new CornerRadius(4));
            BindTemplate(border, Border.BackgroundProperty, "Background");
            BindTemplate(border, Border.BorderBrushProperty, "BorderBrush");
            BindTemplate(border, Border.BorderThicknessProperty, "BorderThickness");
            BindTemplate(border, Border.PaddingProperty, "Padding");
            var presenter = new FrameworkElementFactory(typeof(ContentPresenter));
            presenter.SetValue(ContentPresenter.RecognizesAccessKeyProperty, true);
            presenter.SetValue(FrameworkElement.HorizontalAlignmentProperty, HorizontalAlignment.Center);
            presenter.SetValue(FrameworkElement.VerticalAlignmentProperty, VerticalAlignment.Center);
            border.AppendChild(presenter);

            var outline = new FrameworkElementFactory(typeof(Rectangle));
            outline.SetValue(Shape.StrokeProperty, ink);
            outline.SetValue(Shape.StrokeThicknessProperty, 1.0);
            outline.SetValue(Shape.StrokeDashArrayProperty, new DoubleCollection { 2, 2 });
            outline.SetValue(FrameworkElement.MarginProperty, new Thickness(-3));
            var focus = new Style(typeof(Control));
            focus.Setters.Add(new Setter(Control.TemplateProperty, new ControlTemplate(typeof(Control)) { VisualTree = outline }));

            var style = new Style(typeof(Button));
            style.Setters.Add(new Setter(Control.TemplateProperty, new ControlTemplate(typeof(Button)) { VisualTree = border }));
            style.Setters.Add(new Setter(FocusVisualStyleProperty, focus));
            style.Setters.Add(new Setter(Control.BackgroundProperty, face));
            style.Setters.Add(new Setter(Control.ForegroundProperty, text));
            style.Setters.Add(new Setter(Control.BorderBrushProperty, edge));
            style.Setters.Add(new Setter(Control.BorderThicknessProperty, new Thickness(1)));
            style.Setters.Add(new Setter(Control.PaddingProperty, prominent ? new Thickness(16, 6, 16, 6) : new Thickness(11, 4, 11, 4)));
            style.Setters.Add(new Setter(MinHeightProperty, prominent ? 40.0 : 32.0));
            style.Setters.Add(new Setter(Control.FontWeightProperty, prominent ? FontWeights.SemiBold : FontWeights.Normal));
            var pointerOver = new Trigger { Property = IsMouseOverProperty, Value = true };
            pointerOver.Setters.Add(new Setter(Control.BackgroundProperty, hover));
            style.Triggers.Add(pointerOver);
            var disabled = new Trigger { Property = IsEnabledProperty, Value = false };
            disabled.Setters.Add(new Setter(Control.ForegroundProperty, highContrast ? SystemColors.GrayTextBrush : muted));
            style.Triggers.Add(disabled);
            return style;
        }

        private static ControlTemplate CreateMeterTemplate()
        {
            bool animate = SystemParameters.ClientAreaAnimation;
            string markerName = animate ? "PART_GlowRect" : "BusyMarker";
            var frame = new FrameworkElementFactory(typeof(Grid));
            frame.SetValue(UIElement.ClipToBoundsProperty, true);
            var track = new FrameworkElementFactory(typeof(Border), "PART_Track");
            BindTemplate(track, Border.BackgroundProperty, "Background");
            if (SystemParameters.HighContrast)
            {
                BindTemplate(track, Border.BorderBrushProperty, "Foreground");
                track.SetValue(Border.BorderThicknessProperty, new Thickness(1));
            }
            frame.AppendChild(track);

            var indicator = new FrameworkElementFactory(typeof(Grid), "PART_Indicator");
            BindTemplate(indicator, Panel.BackgroundProperty, "Foreground");
            indicator.SetValue(FrameworkElement.HorizontalAlignmentProperty, HorizontalAlignment.Left);
            indicator.SetValue(UIElement.ClipToBoundsProperty, true);
            var marker = new FrameworkElementFactory(typeof(Rectangle), markerName);
            marker.SetValue(FrameworkElement.HorizontalAlignmentProperty, animate ? HorizontalAlignment.Left : HorizontalAlignment.Center);
            marker.SetValue(FrameworkElement.WidthProperty, 0.0);
            BindTemplate(marker, Shape.FillProperty, "Foreground");
            indicator.AppendChild(marker);
            frame.AppendChild(indicator);

            var template = new ControlTemplate(typeof(ProgressBar)) { VisualTree = frame };
            var busy = new Trigger { Property = ProgressBar.IsIndeterminateProperty, Value = true };
            busy.Setters.Add(new Setter(Panel.BackgroundProperty, Brushes.Transparent, "PART_Indicator"));
            busy.Setters.Add(new Setter(FrameworkElement.WidthProperty, 72.0, markerName));
            template.Triggers.Add(busy);
            return template;
        }

        private static void BindTemplate(FrameworkElementFactory element, DependencyProperty property, string source)
        {
            element.SetBinding(property, new Binding(source) { RelativeSource = RelativeSource.TemplatedParent });
        }

        private static FontFamily LoadFont(string directory, string file, string family, string fallback)
        {
            if (string.IsNullOrWhiteSpace(directory) || !File.Exists(Path.Combine(directory, file)))
                return new FontFamily(fallback);
            string fullFolder = Path.GetFullPath(directory).TrimEnd(Path.DirectorySeparatorChar, Path.AltDirectorySeparatorChar)
                + Path.DirectorySeparatorChar;
            return new FontFamily(new Uri(fullFolder, UriKind.Absolute), family);
        }

        private static Brush Gray(byte brightness)
        {
            var brush = new SolidColorBrush(Color.FromRgb(brightness, brightness, brightness));
            brush.Freeze();
            return brush;
        }

        private void EnableWindowClose(bool enabled)
        {
            IntPtr hwnd = new WindowInteropHelper(this).Handle;
            if (hwnd == IntPtr.Zero)
                return;
            IntPtr menu = GetSystemMenu(hwnd, false);
            if (menu == IntPtr.Zero)
                return;
            EnableMenuItem(menu, ScClose, enabled ? 0u : MenuGrayed);
            DrawMenuBar(hwnd);
        }

        [DllImport("user32.dll")]
        private static extern IntPtr GetSystemMenu(IntPtr window, bool revert);

        [DllImport("user32.dll")]
        private static extern uint EnableMenuItem(IntPtr menu, uint item, uint flags);

        [DllImport("user32.dll")]
        private static extern bool DrawMenuBar(IntPtr window);

        private sealed class DialogOwner : Forms.IWin32Window
        {
            public DialogOwner(IntPtr handle) { Handle = handle; }
            public IntPtr Handle { get; private set; }
        }
    }
}
