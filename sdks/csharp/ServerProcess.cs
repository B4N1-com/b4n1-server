using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Net.Sockets;
using System.Text;
using System.Threading;

namespace B4n1.Server
{
    /// <summary>
    /// One app process, ready on <c>host:port</c> before <see cref="Start"/>
    /// returns.
    /// </summary>
    /// <remarks>
    /// The jewel has no binary, so the process to run is the one the caller
    /// built with it. An early exit is reported with the child's own output
    /// instead of a timeout guess, and <see cref="Stop"/> is safe to call twice.
    /// </remarks>
    public sealed class ServerProcess : IDisposable
    {
        private const int TailBytes = 4096;
        private const int PollMilliseconds = 50;

        private readonly object _gate = new object();
        private readonly StringBuilder _output = new StringBuilder();
        private readonly string? _routesPath;
        private readonly IReadOnlyList<string>? _staticFiles;
        private Process? _process;

        public ServerProcess(IReadOnlyList<string>? command, int port, string host = "127.0.0.1",
            IDictionary<string, string>? env = null, string? workingDirectory = null,
            TimeSpan? readyTimeout = null, string? routesPath = null,
            IReadOnlyList<string>? staticFiles = null)
        {
            if (command != null && command.Count == 0)
            {
                throw new ServerError("bad-command", "empty command");
            }

            if (port <= 0)
            {
                throw new ServerError("bad-port", "a listening port is required, got " + port);
            }

            Command = command == null ? null : new List<string>(command);
            Port = port;
            Host = string.IsNullOrEmpty(host) ? "127.0.0.1" : host;
            Environment = env;
            WorkingDirectory = workingDirectory;
            ReadyTimeout = readyTimeout ?? TimeSpan.FromSeconds(10);
            _routesPath = routesPath;
            _staticFiles = staticFiles;
        }

        /// <summary>An engine process: the resolved binary serves with <c>serve --addr</c>.</summary>
        public static ServerProcess Engine(int port, IDictionary<string, string>? env = null) =>
            new ServerProcess(null, port, env: env);

        private IReadOnlyList<string> ResolvedCommand()
        {
            if (Command != null)
            {
                return Command;
            }

            if (Environment != null)
            {
                foreach (var pair in Environment)
                {
                    System.Environment.SetEnvironmentVariable(pair.Key, pair.Value);
                }
            }

            var binary = Resolver.Resolve(SdkInfo.Version);
            var args = new List<string> { binary, "serve", "--addr", Host + ":" + Port };
            if (_routesPath != null)
            {
                args.Add("--routes");
                args.Add(_routesPath);
            }

            if (_staticFiles != null)
            {
                foreach (var spec in _staticFiles)
                {
                    args.Add("--static");
                    args.Add(spec);
                }
            }

            return args;
        }

        public IReadOnlyList<string>? Command { get; }

        public string Host { get; }

        public int Port { get; }

        public IDictionary<string, string>? Environment { get; }

        public string? WorkingDirectory { get; }

        public TimeSpan ReadyTimeout { get; }

        public string BaseUrl => "http://" + Host + ":" + Port;

        public int Pid
        {
            get
            {
                lock (_gate)
                {
                    return _process?.Id ?? 0;
                }
            }
        }

        public Client Client() => new Client(BaseUrl);

        public string OutputTail()
        {
            lock (_gate)
            {
                var text = _output.ToString();
                return text.Length <= TailBytes ? text.Trim() : text.Substring(text.Length - TailBytes).Trim();
            }
        }

        public ServerProcess Start()
        {
            lock (_gate)
            {
                if (_process != null)
                {
                    throw new ServerError("already-started", "this ServerProcess is running");
                }

                var launch = ResolvedCommand();
                var info = new ProcessStartInfo
                {
                    FileName = launch[0],
                    UseShellExecute = false,
                    RedirectStandardOutput = true,
                    RedirectStandardError = true,
                    CreateNoWindow = true,
                };
                for (var i = 1; i < launch.Count; i++)
                {
                    info.ArgumentList.Add(launch[i]);
                }

                if (!string.IsNullOrEmpty(WorkingDirectory))
                {
                    info.WorkingDirectory = WorkingDirectory!;
                }

                if (Environment != null)
                {
                    foreach (var pair in Environment)
                    {
                        info.Environment[pair.Key] = pair.Value;
                    }
                }

                _output.Clear();
                var process = new Process { StartInfo = info };
                process.OutputDataReceived += Capture;
                process.ErrorDataReceived += Capture;
                try
                {
                    process.Start();
                }
                catch (Exception exc)
                {
                    process.Dispose();
                    throw new ServerError("spawn-failed", launch[0] + ": " + exc.Message);
                }

                process.BeginOutputReadLine();
                process.BeginErrorReadLine();
                _process = process;
                var deadline = DateTime.UtcNow + ReadyTimeout;
                while (true)
                {
                    if (process.HasExited)
                    {
                        var detail = "exit " + process.ExitCode + "; output: " + OutputTail();
                        Stop();
                        throw new ServerError("server-exited", detail);
                    }

                    if (Accepting())
                    {
                        return this;
                    }

                    if (DateTime.UtcNow >= deadline)
                    {
                        var detail = "no answer on " + BaseUrl + " after " + ReadyTimeout.TotalSeconds + "s";
                        Stop();
                        throw new ServerError("server-not-ready", detail);
                    }

                    Thread.Sleep(PollMilliseconds);
                }
            }
        }

        /// <summary>Terminate, then kill if it ignores the signal. Safe twice.</summary>
        public void Stop(TimeSpan? grace = null)
        {
            Process? process;
            lock (_gate)
            {
                process = _process;
                _process = null;
            }

            if (process == null)
            {
                return;
            }

            try
            {
                if (!process.HasExited)
                {
                    Signals.Terminate(process.Id);
                    var window = grace ?? TimeSpan.FromSeconds(5);
                    if (!process.WaitForExit((int)window.TotalMilliseconds))
                    {
                        process.Kill(entireProcessTree: true);
                        process.WaitForExit();
                    }
                }
            }
            catch (InvalidOperationException)
            {
                // The process exited between the check and the signal.
            }
            finally
            {
                process.Dispose();
            }
        }

        public void Dispose() => Stop();

        private void Capture(object sender, DataReceivedEventArgs args)
        {
            if (args.Data == null)
            {
                return;
            }

            lock (_gate)
            {
                _output.AppendLine(args.Data);
            }
        }

        private bool Accepting()
        {
            try
            {
                using var probe = new TcpClient();
                var connecting = probe.ConnectAsync(Host, Port);
                if (!connecting.Wait(250))
                {
                    return false;
                }

                return probe.Connected;
            }
            catch (Exception exc) when (exc is SocketException || exc is AggregateException)
            {
                return false;
            }
        }
    }
}
