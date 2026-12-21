# frozen_string_literal: true

# Resolver contract (four states) and the default engine path for the Ruby SDK.
# Loaded from test/run.rb so the suite keeps one entry point.

require "digest"
require "fileutils"
require "tmpdir"
require "json"

def run_resolver_checks(check, assert_equal, expect_error, free_port)
  resolver = B4n1::Server::Resolver
  version = B4n1::Server::VERSION
  plat = resolver.platform_key
  raise "platform not published: #{RbConfig::CONFIG['host_os']}" if plat.nil?

  asset = resolver.asset_name(plat)
  root = Dir.mktmpdir("b4n1-server-ruby-fixture-")
  tag = File.join(root, "v#{version}")
  FileUtils.mkdir_p(tag)
  fake_engine = File.join(tag, asset)
  fake_source = <<~SH
    #!/bin/sh
    echo "engine $*" >> "$B4N1_FIXTURE_MARKER"
    echo "b4n1-server #{version}"
  SH
  File.write(fake_engine, fake_source)
  File.chmod(0o755, fake_engine)
  sums_text = "#{Digest::SHA256.file(fake_engine).hexdigest}  #{asset}\n"
  File.write(File.join(tag, "SHA256SUMS"), sums_text)

  http = TCPServer.new("127.0.0.1", free_port.call)
  base = "http://127.0.0.1:#{http.addr[1]}"
  serve = Thread.new do
    loop do
      conn = begin
        http.accept
      rescue StandardError
        break
      end
      begin
        line = conn.gets.to_s
        path = line.split(" ")[1].to_s
        file = File.join(root, path)
        if File.file?(file) && file.start_with?(root)
          body = File.binread(file)
          conn.write("HTTP/1.1 200 OK\r\nContent-Length: #{body.bytesize}\r\nConnection: close\r\n\r\n#{body}")
        else
          conn.write("HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
        end
      rescue StandardError
        nil
      ensure
        conn.close
      end
    end
  end

  with_env = lambda do |values, &block|
    keys = %w[B4N1_SERVER_BIN B4N1_SERVER_CACHE_DIR B4N1_SERVER_RELEASE_BASE_URL B4N1_FIXTURE_MARKER]
    saved = keys.to_h { |k| [k, ENV[k]] }
    keys.each { |k| ENV.delete(k) }
    values.each { |k, v| ENV[k] = v }
    begin
      block.call
    ensure
      keys.each { |k| saved[k].nil? ? ENV.delete(k) : ENV[k] = saved[k] }
    end
  end
  dead = "http://127.0.0.1:1"
  cached = lambda do |cache|
    File.join(cache, "b4n1", "b4n1-server", version, plat, asset)
  end
  new_cache = -> { Dir.mktmpdir("b4n1-server-ruby-cache-") }

  check.call("resolver helper: parseSums, assetName, platformKey") do
    sums = resolver.parse_sums("abc123  one.bin\ndef456 *two.exe\nbad line here\n")
    assert_equal.call({ "one.bin" => "abc123", "two.exe" => "def456" }, sums, "sums")
    assert_equal.call("b4n1-server-linux-amd64", resolver.asset_name("linux-amd64"), "linux")
    assert_equal.call("b4n1-server-windows-amd64.exe", resolver.asset_name("windows-amd64"), "win")
  end

  check.call("a. empty cache downloads, verifies, caches and executes") do
    cache = new_cache.call
    marker = File.join(cache, "marker")
    with_env.call("B4N1_SERVER_CACHE_DIR" => cache, "B4N1_SERVER_RELEASE_BASE_URL" => base,
                  "B4N1_FIXTURE_MARKER" => marker) do
      found = resolver.resolve(version)
      assert_equal.call(cached.call(cache), found, "path")
      raise "not executable" unless File.executable?(found)

      system({ "B4N1_FIXTURE_MARKER" => marker }, found, "--version", out: File::NULL)
    end
    raise "engine did not run" unless File.read(marker).include?("engine --version")
  end

  check.call("b. full cache works with the release URL dead") do
    cache = new_cache.call
    first = nil
    second = nil
    with_env.call("B4N1_SERVER_CACHE_DIR" => cache, "B4N1_SERVER_RELEASE_BASE_URL" => base) do
      first = resolver.resolve(version)
    end
    with_env.call("B4N1_SERVER_CACHE_DIR" => cache, "B4N1_SERVER_RELEASE_BASE_URL" => dead) do
      second = resolver.resolve(version)
    end
    assert_equal.call(first, second, "path")
  end

  check.call("c. bad checksum fails typed and never executes") do
    cache = new_cache.call
    marker = File.join(cache, "marker")
    sums = File.join(tag, "SHA256SUMS")
    File.write(sums, "#{'0' * 64}  #{asset}\n")
    begin
      with_env.call("B4N1_SERVER_CACHE_DIR" => cache, "B4N1_SERVER_RELEASE_BASE_URL" => base,
                    "B4N1_FIXTURE_MARKER" => marker) do
        error = begin
          resolver.resolve(version)
          raise "expected ResolveError"
        rescue B4n1::Server::ResolveError => exc
          exc
        end
        raise "wrong error: #{error.message}" unless error.message.include?("server-checksum-mismatch")
      end
    ensure
      File.write(sums, sums_text)
    end
    raise "cached binary exists" if File.exist?(cached.call(cache))
    raise "engine executed" if File.exist?(marker)
  end

  check.call("c2. missing checksum entry fails typed") do
    cache = new_cache.call
    sums = File.join(tag, "SHA256SUMS")
    File.write(sums, "")
    begin
      with_env.call("B4N1_SERVER_CACHE_DIR" => cache, "B4N1_SERVER_RELEASE_BASE_URL" => base) do
        error = begin
          resolver.resolve(version)
          raise "expected ResolveError"
        rescue B4n1::Server::ResolveError => exc
          exc
        end
        raise "wrong error: #{error.message}" unless error.message.include?("server-checksum-missing")
      end
    ensure
      File.write(sums, sums_text)
    end
  end

  check.call("d. explicit binary wins with empty cache and dead URL") do
    cache = new_cache.call
    explicit = File.join(root, "explicit-engine")
    File.write(explicit, fake_source)
    File.chmod(0o755, explicit)
    found = nil
    with_env.call("B4N1_SERVER_BIN" => explicit, "B4N1_SERVER_CACHE_DIR" => cache,
                  "B4N1_SERVER_RELEASE_BASE_URL" => dead) do
      found = resolver.resolve(version)
    end
    assert_equal.call(explicit, found, "path")
    leftovers = Dir.children(cache).reject { |name| name == "marker" }
    assert_equal.call([], leftovers, "cache untouched")
  end

  check.call("missing explicit binary and offline empty cache are typed") do
    with_env.call("B4N1_SERVER_BIN" => File.join(root, "does-not-exist")) do
      error = begin
        resolver.resolve(version)
        raise "expected ResolveError"
      rescue B4n1::Server::ResolveError => exc
        exc
      end
      raise "wrong error: #{error.message}" unless error.message.include?("server-binary-not-found")
    end
    cache = new_cache.call
    with_env.call("B4N1_SERVER_CACHE_DIR" => cache, "B4N1_SERVER_RELEASE_BASE_URL" => dead) do
      error = begin
        resolver.resolve(version)
        raise "expected ResolveError"
      rescue B4n1::Server::ResolveError => exc
        exc
      end
      raise "wrong error: #{error.message}" unless error.message.include?("server-download-failed")
      raise "asset missing" unless error.message.include?(asset)
    end
  end

  check.call("default engine: ServerProcess runs the resolved engine with serve verbs") do
    explicit = File.join(root, "engine-for-process")
    double_path = File.expand_path("../support/double_server.rb", __dir__)
    ruby_bin = RbConfig.ruby
    File.write(explicit, <<~SH)
      #!/bin/sh
      echo "engine $*" >> "$B4N1_FIXTURE_MARKER"
      port=""
      prev=""
      for arg in "$@"; do
        if [ "$prev" = "--addr" ]; then port="${arg##*:}"; fi
        prev="$arg"
      done
      if [ -n "$port" ]; then exec "#{ruby_bin}" "#{double_path}" "$port"; fi
      echo b4n1-server
    SH
    File.chmod(0o755, explicit)
    port = free_port.call
    marker = File.join(root, "process-marker")
    with_env.call("B4N1_SERVER_BIN" => explicit, "B4N1_FIXTURE_MARKER" => marker) do
      server = B4n1::Server::ServerProcess.new(nil, port: port)
      server.start
      begin
        answer = server.client(timeout: 5).get("/")
        assert_equal.call(200, answer.status, "status")
        assert_equal.call("double", answer.json["server"], "server")
      ensure
        server.stop
      end
    end
    raise "engine did not run with serve" unless File.read(marker).include?("engine serve --addr")
  end
ensure
  if defined?(http) && http
    begin
      http.close
      serve.kill if defined?(serve) && serve
    rescue StandardError
      nil
    end
  end
  FileUtils.rm_rf(root) if defined?(root) && root
end
