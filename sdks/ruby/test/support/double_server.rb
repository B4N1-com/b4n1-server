# frozen_string_literal: true

# HTTP double with the routes the SDK test needs.
#
# It stands in for the application the user builds with b4n1-server, so the
# test runs offline and never needs a compiled artefact. Raw sockets keep HEAD,
# 302 and a bare port probe behaving exactly as the client expects.

require "json"
require "socket"

port = (ARGV[0] || "0").to_i
server = TCPServer.new("127.0.0.1", port)

REASONS = { 200 => "OK", 201 => "Created", 302 => "Found", 404 => "Not Found" }.freeze

def respond(conn, status, body, content_type = "application/json", extra = {})
  head = +"HTTP/1.1 #{status} #{REASONS.fetch(status, 'OK')}\r\n"
  head << "Content-Type: #{content_type}\r\n"
  head << "Content-Length: #{body.bytesize}\r\n"
  head << "Connection: close\r\n"
  extra.each { |name, value| head << "#{name}: #{value}\r\n" }
  conn.write(head + "\r\n" + body)
end

loop do
  conn = server.accept
  head = +""
  while !head.include?("\r\n\r\n")
    chunk = begin
      conn.readpartial(1024)
    rescue StandardError
      nil
    end
    break if chunk.nil?

    head << chunk
    break if head.bytesize > 65_536
  end
  unless head.include?("\r\n\r\n")
    # A bare port probe (the readiness poll): accept and close, no answer.
    conn.close
    next
  end

  headers_block, body = head.split("\r\n\r\n", 2)
  lines = headers_block.split("\r\n")
  method, path = lines.shift.to_s.split(" ")
  headers = {}
  lines.each do |line|
    name, value = line.split(":", 2)
    headers[name.downcase] = value.strip if value
  end
  body ||= +""
  length = headers["content-length"].to_i
  while body.bytesize < length
    chunk = begin
      conn.readpartial(length - body.bytesize)
    rescue StandardError
      nil
    end
    break if chunk.nil?

    body << chunk
  end

  case
  when method == "HEAD"
    respond(conn, 200, +"")
  when method == "GET" && path == "/"
    respond(conn, 200, JSON.generate("ok" => true, "server" => "double"))
  when method == "GET" && path == "/text"
    respond(conn, 200, "hola año", "text/plain; charset=utf-8")
  when method == "GET" && path == "/redirect"
    respond(conn, 302, +"", "text/plain", "Location" => "/text")
  when method == "GET" && path == "/auth"
    respond(conn, 200, JSON.generate("authorization" => headers["authorization"]))
  when method == "POST" && path == "/echo"
    respond(conn, 201, body)
  else
    respond(conn, 404, JSON.generate("error" => "urn:b4n1:error:route-not-found"))
  end
  conn.close
end
