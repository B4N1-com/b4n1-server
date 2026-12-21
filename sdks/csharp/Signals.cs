using System;
using System.Diagnostics;
using System.Runtime.InteropServices;

namespace B4n1.Server
{
    /// <summary>
    /// Graceful termination for a child process.
    /// </summary>
    /// <remarks>
    /// The BCL's <see cref="Process.Kill()"/> is SIGKILL, so a graceful stop
    /// needs the libc call. On Windows there is no SIGTERM: the caller's grace
    /// window expires and the process is killed, which is documented in the
    /// README rather than hidden.
    /// </remarks>
    internal static class Signals
    {
        private const int SigTerm = 15;

        [DllImport("libc", SetLastError = true)]
        private static extern int kill(int pid, int signal);

        public static void Terminate(int pid)
        {
            if (OperatingSystem.IsWindows() || pid <= 0)
            {
                return;
            }

            try
            {
                kill(pid, SigTerm);
            }
            catch (DllNotFoundException)
            {
                // No libc to call: Stop still kills after the grace window.
            }
            catch (EntryPointNotFoundException)
            {
                // Same: the grace window expires and Kill takes over.
            }
        }
    }
}
