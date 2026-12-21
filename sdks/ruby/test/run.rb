# frozen_string_literal: true

# SDK test: start the server, make a request, read the answer.
#
# Offline and self-contained — the "server" is the stdlib socket double in
# test/support, launched through ServerProcess, which is the code path under
# test. No test framework: a consumer installing the gem does not get one.
# The double lives in support/ on purpose: the SDK suite detector runs every
# test/*.rb, and a server loop is not a test.

$LOAD_PATH.unshift File.expand_path("../lib", __dir__)

require_relative "support/resolver_checks"

require "b4n1_server"
require "rbconfig"
require "socket"

$pass = 0
$fail = 0

def check(name)
  yield
  $pass += 1
  puts "  ✅ #{name}"
rescue StandardError => exc
  $fail += 1
  puts "  ❌ #{name} — #{exc.message}"
end

def assert_equal(expected, actual, what = "")
  return if expected == actual

  raise "#{what}: expected #{expected.inspect}, got #{actual.inspect}"
end

def expect_error(code)
  begin
    yield
  rescue B4n1::Server::ServerError => exc
    expected = B4n1::Server::ServerError::PREFIX + code
    raise "expected #{code}, got #{exc.code}" unless exc.code == expected

    return exc
  end
  raise "expected ServerError #{code}, nothing was raised"
end

def free_port
  probe = TCPServer.new("127.0.0.1", 0)
  port = probe.addr[1]
  probe.close
  port
end

double = File.expand_path("support/double_server.rb", __dir__)
port = free_port
server = B4n1::Server::ServerProcess.new([RbConfig.ruby, double, port.to_s], port: port)
server.start
client = server.client(timeout: 5)

puts "== b4n1-server Ruby SDK =="

check("1. exists and is correct: GET / answers JSON") do
  answer = client.get("/")
  assert_equal(200, answer.status, "status")
  assert_equal({ "ok" => true, "server" => "double" }, answer.json, "body")
  assert_equal(answer.length.to_s, answer.header("content-length"), "content-length")
end

check("POST /echo answers 201 with the same body") do
  answer = client.post("/echo", { "a" => 1 })
  assert_equal(201, answer.status, "status")
  assert_equal({ "a" => 1 }, answer.json, "body")
end

check("a text body decodes as utf8") do
  assert_equal("hola año", client.get("/text").text, "text")
end

check("HEAD keeps the status and has no body") do
  answer = client.head("/")
  assert_equal(200, answer.status, "status")
  assert_equal(0, answer.length, "body length")
end

check("2. exists and is wrong: 404 is an answer, not a crash") do
  answer = client.get("/no-existe")
  assert_equal(404, answer.status, "status")
  raise "typed error missing from the body" unless answer.text.include?("urn:b4n1:error:route-not-found")
end

check("4. must not exist and is correctly absent: a 3xx is not followed") do
  answer = client.get("/redirect")
  assert_equal(302, answer.status, "status")
  assert_equal("/text", answer.header("location"), "location")
end

check("the bearer token reaches the server") do
  answer = server.client(timeout: 5, token: "secret").get("/auth")
  assert_equal({ "authorization" => "Bearer secret" }, answer.json, "body")
end

check("a non-JSON body is a typed invalid-json") do
  expect_error("invalid-json") { client.get("/text").json }
end

check("an early exit names the reason and leaves no process") do
  process = B4n1::Server::ServerProcess.new([RbConfig.ruby, "-e", "exit 3"], port: free_port)
  error = expect_error("server-exited") { process.start }
  raise "the exit code is missing from #{error.detail.inspect}" unless error.detail.include?("exit 3")

  assert_equal(nil, process.pid, "pid")
end

check("a port is required and a missing one is typed") do
  expect_error("bad-port") { B4n1::Server::ServerProcess.new([RbConfig.ruby], port: 0) }
  expect_error("bad-command") { B4n1::Server::ServerProcess.new([], port: 1234) }
end

check("a base URL that is not http(s) is typed") do
  expect_error("bad-base-url") { B4n1::Server::Client.new("nope") }
end

check("a server that never listens is typed, not a guess") do
  process = B4n1::Server::ServerProcess.new(
    [RbConfig.ruby, "-e", "sleep 5"], port: free_port, ready_timeout: 0.6
  )
  expect_error("server-not-ready") { process.start }
end

check("start twice is typed") do
  expect_error("already-started") { server.start }
end

check("stop is idempotent and the port stops answering") do
  port = free_port
  process = B4n1::Server::ServerProcess.new([RbConfig.ruby, double, port.to_s], port: port)
  process.start
  assert_equal(200, process.client(timeout: 5).get("/").status, "status")
  process.stop
  assert_equal(nil, process.pid, "pid")
  process.stop
  expect_error("transport") { B4n1::Server::Client.new("http://127.0.0.1:#{port}", timeout: 1).get("/") }
end

run_resolver_checks(method(:check), method(:assert_equal), method(:expect_error), method(:free_port))

server.stop

puts format("%d passed, %d failed", $pass, $fail)
exit($fail.zero? ? 0 : 1)
