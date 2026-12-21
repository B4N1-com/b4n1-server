# frozen_string_literal: true

require "json"

module B4n1
  module Server
    # One answer from the server: status, headers and the raw body.
    #
    # A 3xx, 4xx or 5xx is a real answer, not an exception: the caller decides
    # what it means. Only a failure to speak HTTP at all raises ServerError.
    class Response
      attr_reader :status, :headers, :body

      def initialize(status, headers, body)
        @status = status
        @headers = {}
        (headers || {}).each { |name, value| @headers[name.to_s.downcase] = value.to_s }
        @body = body || +""
      end

      def text
        @body.dup.force_encoding(Encoding::UTF_8)
      end

      def json
        JSON.parse(text)
      rescue JSON::ParserError => exc
        raise ServerError.new("invalid-json", exc.message)
      end

      def header(name, default = nil)
        @headers[name.to_s.downcase] || default
      end

      def length
        @body.bytesize
      end
    end
  end
end
