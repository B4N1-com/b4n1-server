# frozen_string_literal: true

# Handler mode: one callable per route, the SDK serves the wire.
# Mirror of the python reference (python/HANDLER-MODE.md).
require "json"
require "socket"

module B4n1Server
  # One request as the handler sees it.
  class Request
    attr_reader :method, :path, :query, :headers, :body
    attr_accessor :params

    def initialize(method:, path:, query: {}, headers: {}, body: "")
      @method = method
      @path = path
      @query = query
      @headers = headers.transform_keys(&:downcase)
      @body = body
      @params = {}
    end

    def json
      JSON.parse(@body)
    rescue JSON::ParserError => e
      raise ArgumentError, "body is not JSON: #{e.message}"
    end

    def header(name, fallback = nil)
      @headers[name.downcase] || fallback
    end
  end

  # One answer: status, headers and the raw body.
  class HandlerResponse
    attr_reader :status, :body, :headers

    def initialize(status: 200, body: "", headers: {})
      @status = status
      @body = body.to_s
      @headers = headers
    end
  end

  # Route table: exact paths and {name} patterns, most specific first.
  class HandlerApp
    def initialize(routes = {})
      @exact = {}
      @patterns = []
      routes.each { |path, fn| add(path, fn) }
    end

    def add(path, fn)
      if path.include?("{")
        names = []
        source = +""
        path.split(/(\{[a-z_]+\})/).each do |part|
          if (m = /\A\{([a-z_]+)\}\z/.match(part))
            names << m[1]
            source << "([^/]+)"
          else
            source << Regexp.escape(part)
          end
        end
        @patterns << { re: Regexp.new("\\A#{source}\\z"), names: names, fn: fn }
        @patterns.sort_by! { |p| -p[:re].source.length }
      else
        @exact[path] = fn
      end
      self
    end

    def match(path)
      return [@exact[path], {}] if @exact.key?(path)

      @patterns.each do |p|
        found = p[:re].match(path)
        next unless found

        params = {}
        p[:names].each_with_index { |name, i| params[name] = found[i + 1] }
        return [p[:fn], params]
      end
      [nil, {}]
    end

    def handle(req)
      fn, params = match(req.path)
      return HandlerResponse.new(status: 404, body: "not found") unless fn

      req.params = params
      adapt(fn.call(req))
    rescue StandardError => e
      warn "#{e.class}: #{e.message}"
      HandlerResponse.new(status: 500, body: "handler failed: #{e.message}")
    end

    # The handler's answer into a response; refusals are explicit.
    def adapt(answer)
      return answer if answer.is_a?(HandlerResponse)
      raise ArgumentError, "handler returned nothing: it must return a Hash or a HandlerResponse" if answer.nil?
      raise ArgumentError, "handler returned #{answer.class}: expected a Hash or a HandlerResponse" unless answer.is_a?(Hash)

      headers = (answer[:headers] || {}).dup
      if answer[:redirect]
        headers["Location"] = answer[:redirect]
        return HandlerResponse.new(status: 302, headers: headers)
      end
      has_text = answer.key?(:text)
      has_json = answer.key?(:json)
      raise ArgumentError, "handler answered text AND json: a response has one body" if has_text && has_json

      status = answer[:status] || 200
      if has_json
        headers["Content-Type"] ||= "application/json; charset=utf-8"
        return HandlerResponse.new(status: status, body: JSON.generate(answer[:json]), headers: headers)
      end
      if has_text
        headers["Content-Type"] ||= "text/plain; charset=utf-8"
        return HandlerResponse.new(status: status, body: answer[:text].to_s, headers: headers)
      end
      HandlerResponse.new(status: status, headers: headers)
    end

    # Minimal HTTP/1.1 loop over the stdlib socket (the wire, no framework).
    def run(port: 8600, host: "127.0.0.1")
      server = TCPServer.new(host, port)
      loop do
        socket = server.accept
        Thread.new(socket) { |sock| serve_one(sock) }
      end
    end

    private

    def serve_one(sock)
      line = sock.gets.to_s
      method, target = line.split(" ")
      headers = {}
      while (h = sock.gets) && h != "\r\n"
        k, v = h.split(": ", 2)
        headers[k.to_s.downcase] = v.to_s.strip
      end
      length = headers["content-length"].to_i
      body = length.positive? ? sock.read(length) : ""
      path, query_string = target.to_s.split("?", 2)
      query = {}
      query_string.to_s.split("&").each do |pair|
        k, v = pair.split("=", 2)
        query[k] = v.to_s unless k.to_s.empty?
      end
      res = handle(Request.new(method: method, path: path, query: query, headers: headers, body: body))
      sock.write "HTTP/1.1 #{res.status} X\r\n"
      res.headers.each { |k, v| sock.write "#{k}: #{v}\r\n" }
      sock.write "Content-Length: #{res.body.bytesize}\r\nConnection: close\r\n\r\n"
      sock.write res.body
    ensure
      sock.close
    end
  end
end
