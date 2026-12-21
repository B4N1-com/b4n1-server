# frozen_string_literal: true

require "json"
require "net/http"
require "uri"

module B4n1
  module Server
    # HTTP client for an application served by b4n1-server.
    #
    # The server is a link-time library: it ships no binary, so what this client
    # talks to is the application the user built with it. Standard library only.
    #
    # Redirects are NOT followed: the server decides status and `Location`, and
    # a client that hides them cannot report what the server actually answered.
    class Client
      DEFAULT_TIMEOUT = 10.0

      attr_reader :base_url
      attr_accessor :timeout, :token

      def initialize(base_url, timeout: DEFAULT_TIMEOUT, token: nil)
        unless base_url.is_a?(String) && base_url.match?(%r{\Ahttps?://})
          raise ServerError.new("bad-base-url", base_url.inspect)
        end
        @base_url = base_url.sub(%r{/+\z}, "")
        @timeout = timeout.to_f
        @token = token
      end

      def request(method, path, body = nil, headers = {})
        target = path.start_with?("/") ? path : "/#{path}"
        payload = encode(body)
        sent = { "user-agent" => "b4n1-server-ruby/#{VERSION}" }
        sent["authorization"] = "Bearer #{@token}" if @token && !@token.to_s.empty?
        headers.each { |name, value| sent[name.to_s.downcase] = value.to_s }
        sent["content-type"] = "application/json" if payload && !sent.key?("content-type")

        uri = URI.parse(@base_url + target)
        http = Net::HTTP.new(uri.host, uri.port)
        http.use_ssl = uri.scheme == "https"
        http.open_timeout = @timeout
        http.read_timeout = @timeout
        request = Net::HTTPGenericRequest.new(
          method.to_s.upcase, !payload.nil?, true, uri.request_uri, sent
        )
        request.body = payload if payload
        answer = http.start { |connection| connection.request(request) }
        received = {}
        answer.each_header { |name, value| received[name] = value }
        Response.new(answer.code.to_i, received, answer.body)
      rescue ServerError
        raise
      rescue StandardError => exc
        raise ServerError.new("transport", exc.message)
      end

      def get(path, headers = {})
        request("GET", path, nil, headers)
      end

      def post(path, body = nil, headers = {})
        request("POST", path, body, headers)
      end

      def put(path, body = nil, headers = {})
        request("PUT", path, body, headers)
      end

      def delete(path, headers = {})
        request("DELETE", path, nil, headers)
      end

      def head(path, headers = {})
        request("HEAD", path, nil, headers)
      end

      private

      def encode(body)
        return nil if body.nil?
        return body if body.is_a?(String)

        JSON.generate(body)
      rescue JSON::GeneratorError => exc
        raise ServerError.new("invalid-body", exc.message)
      end
    end
  end
end
