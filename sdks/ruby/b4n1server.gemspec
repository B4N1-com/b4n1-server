# frozen_string_literal: true

require_relative "lib/b4n1_server/version"

Gem::Specification.new do |spec|
  spec.name = "b4n1server"
  spec.version = B4n1::Server::VERSION
  spec.summary = "b4n1-server SDK: HTTP client and process control"
  spec.description = "HTTP client and process control for an application served by " \
                     "b4n1-server. Standard library only."
  spec.authors = ["B4N1"]
  spec.license = "BUSL-1.1"
  spec.required_ruby_version = ">= 2.7"
  spec.files = Dir["lib/**/*.rb", "README.md", "LICENSE", "EULA.txt"]
  spec.require_paths = ["lib"]
  spec.homepage = "https://b4n1.com"
end
