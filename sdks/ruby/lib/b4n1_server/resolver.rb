# frozen_string_literal: true

require "digest"
require "fileutils"
require "net/http"
require "rbconfig"
require "tmpdir"
require "uri"

module B4n1
  module Server
    # Typed resolution failure (the message prefix is the code).
    class ResolveError < StandardError; end

    # Locate the `b4n1-server` engine without embedding it (§10m):
    # `B4N1_SERVER_BIN` -> verified cache -> release asset + SHA256SUMS.
    module Resolver
      BIN_ENV = "B4N1_SERVER_BIN"
      CACHE_ENV = "B4N1_SERVER_CACHE_DIR"
      BASE_ENV = "B4N1_SERVER_RELEASE_BASE_URL"
      CRATE = "b4n1-server"
      ASSET_PREFIX = "b4n1-server"
      DEFAULT_BASE = "https://github.com/B4N1-com/b4n1-server/releases/download"
      PUBLISHED = %w[
        linux-amd64 linux-arm64 linux-ia32 macos-x64 macos-arm64 windows-amd64 windows-ia32
      ].freeze

      module_function

      def platform_key(os = RbConfig::CONFIG["host_os"], arch = RbConfig::CONFIG["host_cpu"])
        machine = arch.to_s.downcase
        mapped = {
          "x86_64" => "amd64", "amd64" => "amd64",
          "aarch64" => "arm64", "arm64" => "arm64",
          "i386" => "ia32", "i686" => "ia32", "x86" => "ia32"
        }[machine]
        return nil unless mapped

        name = os.to_s.downcase
        return "linux-#{mapped}" if name.include?("linux")
        return "macos-#{mapped == 'arm64' ? 'arm64' : 'x64'}" if name.include?("darwin")
        return "windows-#{mapped}" if name.include?("mswin") || name.include?("mingw")

        nil
      end

      def asset_name(plat)
        plat.start_with?("windows-") ? "#{ASSET_PREFIX}-#{plat}.exe" : "#{ASSET_PREFIX}-#{plat}"
      end

      def cache_root
        override = ENV.fetch(CACHE_ENV, "").strip
        return File.expand_path(override) unless override.empty?

        if RbConfig::CONFIG["host_os"] =~ /mswin|mingw/i
          ENV.fetch("LOCALAPPDATA", File.join(Dir.home, "AppData", "Local"))
        elsif RbConfig::CONFIG["host_os"] =~ /darwin/i
          File.join(Dir.home, "Library", "Caches")
        else
          xdg = ENV.fetch("XDG_CACHE_HOME", "")
          xdg.empty? ? File.join(Dir.home, ".cache") : xdg
        end
      end

      def sha256_of(path)
        Digest::SHA256.file(path).hexdigest
      end

      def parse_sums(text)
        out = {}
        text.each_line do |line|
          parts = line.strip.split(/\s+/)
          next unless parts.length == 2

          out[parts[1].delete_prefix("*")] = parts[0].downcase
        end
        out
      end

      def download(url, dest)
        uri = URI.parse(url)
        attempts = 0
        loop do
          attempts += 1
          raise ResolveError, "download-error: too many redirects for #{url}" if attempts > 6

          http = Net::HTTP.new(uri.host, uri.port)
          http.use_ssl = uri.scheme == "https"
          http.open_timeout = 60
          http.read_timeout = 60
          response = http.get(uri.request_uri)
          if response.is_a?(Net::HTTPRedirection) && response["location"]
            uri = URI.parse(response["location"])
            next
          end
          unless response.is_a?(Net::HTTPSuccess)
            raise ResolveError, "download-error: #{url} answered #{response.code}"
          end

          File.binwrite(dest, response.body)
          return
        end
      end

      def instructions(plat, version, asset)
        shown = plat || "<unsupported platform>"
        dir = File.join(cache_root, "b4n1", CRATE, version, shown)
        "download #{asset} and SHA256SUMS from v#{version} " \
          "(#{DEFAULT_BASE}/v#{version}/), put them in #{dir} " \
          "or set #{BIN_ENV} to the binary path"
      end

      def resolve(version)
        env_bin = ENV.fetch(BIN_ENV, "").strip
        unless env_bin.empty?
          path = File.expand_path(env_bin)
          return path if File.file?(path)

          raise ResolveError,
                "server-binary-not-found: #{BIN_ENV}=#{env_bin} does not exist " \
                "(this variable is the offline door and does not fall back)"
        end

        plat = platform_key
        if plat.nil?
          raise ResolveError,
                "server-unsupported-platform: #{RUBY_PLATFORM} is not published; " \
                "release platforms: #{PUBLISHED.join(', ')}"
        end

        asset = asset_name(plat)
        dir = File.join(cache_root, "b4n1", CRATE, version, plat)
        binary = File.join(dir, asset)
        sums_file = File.join(dir, "SHA256SUMS")

        if File.file?(binary) && File.file?(sums_file)
          expected = parse_sums(File.read(sums_file))[asset]
          return binary if expected && sha256_of(binary) == expected

          File.delete(binary)
        end

        base = ENV.fetch(BASE_ENV, DEFAULT_BASE).sub(%r{/+$}, "")
        tag = "#{base}/v#{version}"
        hint = instructions(plat, version, asset)
        begin
          FileUtils.mkdir_p(dir)
        rescue StandardError => exc
          raise ResolveError, "server-download-failed: cannot create cache #{dir}: #{exc.message}. #{hint}"
        end

        tmp_bin = File.join(dir, ".#{asset}.part")
        tmp_sums = File.join(dir, ".SHA256SUMS.part")
        begin
          download("#{tag}/SHA256SUMS", tmp_sums)
          download("#{tag}/#{asset}", tmp_bin)
        rescue StandardError
          [tmp_bin, tmp_sums].each { |f| File.delete(f) if File.exist?(f) }
          raise ResolveError,
                "server-download-failed: cannot download #{asset} from #{tag} " \
                "(no network or the release does not exist yet). #{hint}"
        end

        expected = parse_sums(File.read(tmp_sums))[asset]
        if expected.nil?
          [tmp_bin, tmp_sums].each { |f| File.delete(f) if File.exist?(f) }
          raise ResolveError, "server-checksum-missing: SHA256SUMS of v#{version} does not list #{asset}. #{hint}"
        end
        got = sha256_of(tmp_bin)
        if got != expected
          [tmp_bin, tmp_sums].each { |f| File.delete(f) if File.exist?(f) }
          raise ResolveError,
                "server-checksum-mismatch: #{asset} expected #{expected} and got #{got}; " \
                "it is NOT executed (download it again from the official release)"
        end

        File.chmod(0o755, tmp_bin)
        File.rename(tmp_sums, sums_file)
        File.rename(tmp_bin, binary)
        binary
      end
    end
  end
end
