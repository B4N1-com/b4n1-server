# frozen_string_literal: true

require "json"
require "socket"
require "tempfile"

module B4n1
  module Server
    # One server process, ready on host:port before `start` returns.
    #
    # With no command, the `b4n1-server` engine is resolved through Resolver
    # and run as `b4n1-server serve --addr HOST:PORT`, adding `--routes FILE`
    # and `--static PREFIX=DIR` when given. A custom command is still accepted
    # for an application the caller linked with the library.
    #
    # The child gets its own process group (`pgroup: true`), so `stop` signals
    # the group and never the Ruby process running it.
    class ServerProcess
      READY_TIMEOUT = 10.0
      POLL_INTERVAL = 0.05

      attr_reader :command, :host, :port, :env, :cwd, :ready_timeout, :routes, :static

      def initialize(command = nil, port:, host: "127.0.0.1", env: {}, chdir: nil,
                     ready_timeout: READY_TIMEOUT, routes: nil, static: [])
        if !command.nil? && command.empty?
          raise ServerError.new("bad-command", "empty command")
        end
        if port.to_i <= 0
          raise ServerError.new("bad-port", "a listening port is required, got #{port.inspect}")
        end

        @command = command.nil? ? nil : command.map(&:to_s)
        @host = host
        @port = port.to_i
        @env = env.transform_keys(&:to_s)
        @cwd = chdir
        @ready_timeout = ready_timeout.to_f
        @routes = routes
        @static = static.map(&:to_s)
        @temp_files = []
        @pid = nil
        @log = nil
      end

      def base_url
        "http://#{@host}:#{@port}"
      end

      def client(**kwargs)
        Client.new(base_url, **kwargs)
      end

      def pid
        @pid
      end

      def output_tail
        return "" unless @log

        @log.flush
        content = File.read(@log.path)
        content.bytesize > 4096 ? content.byteslice(-4096, 4096) : content
      rescue StandardError
        ""
      end

      def engine_command
        binary = Resolver.resolve(VERSION)
        args = [binary, "serve", "--addr", "#{@host}:#{@port}"]
        unless @routes.nil?
          if @routes.is_a?(String)
            args += ["--routes", @routes]
          else
            file = File.join(Dir.tmpdir, "b4n1-routes-#{Process.pid}-#{rand(1 << 32)}.json")
            File.write(file, JSON.generate(@routes))
            @temp_files << file
            args += ["--routes", file]
          end
        end
        @static.each { |entry| args += ["--static", entry] }
        args
      end

      def start
        raise ServerError.new("already-started", "this ServerProcess is running") if @pid

        launch = @command || engine_command
        @log = Tempfile.new(["b4n1-server-", ".log"])
        options = { out: @log, err: @log, pgroup: true }
        options[:chdir] = @cwd if @cwd
        @pid = Process.spawn(@env, *launch, **options)

        deadline = Time.now + @ready_timeout
        exited = nil
        loop do
          exited ||= reap
          if exited
            detail = "exit #{exited.exitstatus || exited.termsig}; output: #{output_tail}"
            stop
            raise ServerError.new("server-exited", detail)
          end
          return self if accepting?

          if Time.now >= deadline
            detail = "no answer on #{base_url} after #{@ready_timeout}s"
            stop
            raise ServerError.new("server-not-ready", detail)
          end
          sleep POLL_INTERVAL
        end
      rescue Errno::ENOENT => exc
        stop
        raise ServerError.new("spawn-failed", exc.message)
      end

      # Terminate, then kill if it ignores the signal. Safe to call twice.
      def stop(grace = 5.0)
        pid = @pid
        @pid = nil
        signal_group("TERM", pid) if pid
        wait_for_exit(pid, grace) if pid
        close_log
        @temp_files.each { |file| File.delete(file) if File.exist?(file) }
        @temp_files = []
        self
      end

      private

      def reap
        return nil unless @pid

        found, status = Process.wait2(@pid, Process::WNOHANG)
        return nil unless found

        @pid = nil
        status
      rescue Errno::ECHILD
        @pid = nil
        nil
      end

      def wait_for_exit(pid, grace)
        deadline = Time.now + grace
        loop do
          return if Process.waitpid(pid, Process::WNOHANG)

          if Time.now >= deadline
            signal_group("KILL", pid)
            begin
              Process.waitpid(pid)
            rescue Errno::ECHILD
              nil
            end
            return
          end
          sleep POLL_INTERVAL
        end
      rescue Errno::ECHILD
        nil
      end

      def signal_group(signal, pid)
        Process.kill(signal, -pid)
      rescue Errno::ESRCH, Errno::EPERM
        nil
      end

      def accepting?
        socket = Socket.tcp(@host, @port, connect_timeout: 0.25)
        socket.close
        true
      rescue StandardError
        false
      end

      def close_log
        return unless @log

        @log.close!
        @log = nil
      end
    end
  end
end
