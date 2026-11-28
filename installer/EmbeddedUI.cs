using System;
using System.IO;
using System.Threading;
using System.Windows.Threading;
using Microsoft.Win32;
using WixToolset.Dtf.WindowsInstaller;

namespace Portis.Setup
{
    public sealed class EmbeddedUI : IEmbeddedUI
    {
        private const int InstallFailure = 1603;
        private const string InstallerKey = @"Software\Portis\Installer";
        private Thread uiThread;
        private SetupWindow window;
        private string installPath;
        private string productCode;
        private string installError;
        private int result = InstallFailure;
        private long totalTicks;
        private long ticks;
        private int ticksPerAction;
        private int lastPercent = -1;

        public bool Initialize(Session session, string resourcePath, ref InstallUIOptions uiLevel)
        {
            if ((uiLevel & InstallUIOptions.Full) != InstallUIOptions.Full)
                return false;

            var version = session["PORTISVERSION"];
            productCode = session["ProductCode"];
            var installed = session.EvaluateCondition("Installed");
            var removing = String.Equals(session["REMOVE"], "ALL", StringComparison.OrdinalIgnoreCase);
            var folder = session["INSTALLFOLDER"];
            if (String.IsNullOrEmpty(folder) || installed)
                folder = Registry.GetValue(@"HKEY_CURRENT_USER\" + InstallerKey, "InstallFolder", null) as string;
            if (String.IsNullOrEmpty(folder))
                folder = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "Programs", "Portis");

            var started = false;
            var remove = false;
            Exception uiError = null;
            using (var chosen = new ManualResetEvent(false))
            {
                uiThread = new Thread(() =>
                {
                    try
                    {
                        window = new SetupWindow(version, folder, resourcePath, installed, removing);
                        window.StartRequested += () =>
                        {
                            installPath = window.InstallPath;
                            remove = window.Remove;
                            started = true;
                            chosen.Set();
                        };
                        window.Closed += (sender, args) => window.Dispatcher.BeginInvokeShutdown(DispatcherPriority.Background);
                        window.Show();
                        Dispatcher.Run();
                    }
                    catch (Exception error)
                    {
                        uiError = error;
                    }
                    finally
                    {
                        if (!started) chosen.Set();
                    }
                });
                uiThread.SetApartmentState(ApartmentState.STA);
                uiThread.Start();
                chosen.WaitOne();
                if (!started)
                {
                    uiThread.Join();
                    if (uiError != null) throw new InvalidOperationException("Portis Setup could not open.", uiError);
                    throw new InstallCanceledException();
                }
            }

            try
            {
                if (installed || removing)
                {
                    session["REMOVE"] = remove ? "ALL" : String.Empty;
                    session["REINSTALL"] = remove ? String.Empty : "ALL";
                    if (!remove) session["REINSTALLMODE"] = "amus";
                }
                else
                {
                    session["INSTALLFOLDER"] = installPath;
                }
            }
            catch (Exception error)
            {
                installError = error.Message;
                Shutdown();
                throw;
            }

            uiLevel = InstallUIOptions.NoChange | InstallUIOptions.SourceResolutionOnly;
            return true;
        }

        public MessageResult ProcessMessage(InstallMessage type, Record record, MessageButtons buttons,
                                            MessageIcon icon, MessageDefaultButton defaultButton)
        {
            switch (type)
            {
                case InstallMessage.InstallEnd:
                    if (record != null && record.FieldCount >= 3 &&
                        String.Equals(productCode, record.GetString(2), StringComparison.OrdinalIgnoreCase))
                        result = ToExitCode(record.GetInteger(3));
                    break;
                case InstallMessage.FatalExit:
                case InstallMessage.Error:
                case InstallMessage.OutOfDiskSpace:
                    if (installError == null && record != null) installError = record.ToString();
                    if (buttons == MessageButtons.OK) return MessageResult.OK;
                    break;
                case InstallMessage.ActionStart:
                    ticksPerAction = 0;
                    break;
                case InstallMessage.ActionData:
                    if (ticksPerAction > 0) Advance(ticksPerAction);
                    break;
                case InstallMessage.Progress:
                    if (record != null && record.FieldCount >= 2) ReadProgress(record);
                    break;
            }
            return (MessageResult)0;
        }

        public void Shutdown()
        {
            if (window.Dispatcher.HasShutdownStarted) return;
            var desktop = Path.Combine(installPath, "Portis Desktop.exe");
            window.Dispatcher.BeginInvoke(new Action(() => window.Complete(result, installError, desktop)));
            uiThread.Join();
        }

        private static int ToExitCode(int actionResult)
        {
            // InstallEnd carries an MSI action result. It uses the same values as the action log.
            switch (actionResult)
            {
                case 1:
                case 5: return 0;
                case 2: return 1602;
                case 3: return InstallFailure;
                case 4: return 1604;
                case 6: return 1609;
                case 8: return 1618;
                case 0:
                case 7: return 1626;
                default: return actionResult >= 1000 ? actionResult : InstallFailure;
            }
        }

        private void ReadProgress(Record record)
        {
            var amount = record.GetInteger(2);
            switch (record.GetInteger(1))
            {
                case 0:
                    // During scripting and rollback there is no forward copy total to show.
                    var copying = record.FieldCount >= 4 && record.GetInteger(3) == 0 && record.GetInteger(4) == 1;
                    totalTicks = copying ? Math.Max(0, amount) : 0;
                    ticks = 0;
                    ticksPerAction = 0;
                    UpdateProgress(totalTicks > 0 ? 0 : -1);
                    break;
                case 1:
                    ticksPerAction = record.FieldCount >= 3 && record.GetInteger(3) == 1 ? amount : 0;
                    break;
                case 2:
                    Advance(amount);
                    break;
                case 3:
                    if (totalTicks > 0) totalTicks += Math.Max(0, amount);
                    break;
            }
        }

        private void Advance(int amount)
        {
            if (totalTicks <= 0 || amount <= 0) return;
            ticks += amount;
            UpdateProgress(Math.Max(lastPercent, (int)Math.Min(99, ticks * 100 / totalTicks)));
        }

        private void UpdateProgress(int percent)
        {
            if (percent == lastPercent) return;
            lastPercent = percent;
            window.Dispatcher.BeginInvoke(new Action(() => window.ReportProgress(percent)));
        }
    }
}
