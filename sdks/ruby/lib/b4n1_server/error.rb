# frozen_string_literal: true

module B4n1
  module Server
    # A failed call, with the typed reason in `code` (`urn:b4n1:error:*`).
    #
    # The prefix is added once, so a caller can compare `code` directly without
    # knowing whether the raiser passed the short or the full form.
    class ServerError < StandardError
      PREFIX = "urn:b4n1:error:"

      attr_reader :code, :detail

      def initialize(code, detail = "")
        @code = code.start_with?(PREFIX) ? code : PREFIX + code
        @detail = detail.to_s
        super(@detail.empty? ? @code : "#{@code}: #{@detail}")
      end
    end
  end
end
