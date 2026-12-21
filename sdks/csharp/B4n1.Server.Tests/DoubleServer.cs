using System;
using System.Collections.Generic;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Text;

/// <summary>
/// HTTP double with the routes the SDK test needs.
/// </summary>
/// <remarks>
/// It stands in for the application the user builds with b4n1-server, so the
/// suite runs offline and never needs a compiled artefact. Raw sockets keep
/// HEAD, 302 and a bare port probe behaving exactly as the client expects.
/// </remarks>
internal static class DoubleServer
{
    public static void Run(int port)
    {
        var listener = new TcpListener(IPAddress.Loopback, port);
        listener.Start();
        while (true)
        {
            using var client = listener.AcceptTcpClient();
            try
            {
                Handle(client.GetStream());
            }
            catch (IOException)
            {
                // The probe closed the connection: nothing to answer.
            }
        }
    }

    private static void Handle(NetworkStream stream)
    {
        stream.ReadTimeout = 5000;
        var head = ReadHead(stream);
        if (head == null)
        {
            return;
        }

        var split = IndexOf(head, "\r\n\r\n");
        if (split < 0)
        {
            return;
        }

        var text = Encoding.ASCII.GetString(head, 0, split);
        var lines = text.Split(new[] { "\r\n" }, StringSplitOptions.None);
        var requestLine = lines[0].Split(' ');
        var method = requestLine.Length > 0 ? requestLine[0] : "";
        var path = requestLine.Length > 1 ? requestLine[1] : "/";
        var headers = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase);
        for (var i = 1; i < lines.Length; i++)
        {
            var separator = lines[i].IndexOf(':');
            if (separator <= 0)
            {
                continue;
            }

            headers[lines[i].Substring(0, separator).Trim()] =
                lines[i].Substring(separator + 1).Trim();
        }

        var body = ReadBody(stream, head, split + 4,
            headers.TryGetValue("Content-Length", out var length) ? int.Parse(length) : 0);

        switch ((method, path))
        {
            case ("HEAD", _):
                Respond(stream, 200, null);
                break;
            case ("GET", "/"):
                Respond(stream, 200, "{\"ok\":true,\"server\":\"double\"}");
                break;
            case ("GET", "/text"):
                Respond(stream, 200, "hola año", "text/plain; charset=utf-8");
                break;
            case ("GET", "/redirect"):
                Respond(stream, 302, null, "text/plain", ("Location", "/text"));
                break;
            case ("GET", "/auth"):
                headers.TryGetValue("Authorization", out var authorization);
                Respond(stream, 200, "{\"authorization\":" + Quote(authorization) + "}");
                break;
            case ("POST", "/echo"):
                RespondRaw(stream, 201, body);
                break;
            default:
                Respond(stream, 404, "{\"error\":\"urn:b4n1:error:route-not-found\"}");
                break;
        }
    }

    private static byte[]? ReadHead(Stream stream)
    {
        var data = new List<byte>();
        while (data.Count <= 65536)
        {
            var value = stream.ReadByte();
            if (value < 0)
            {
                return data.Count == 0 ? null : data.ToArray();
            }

            data.Add((byte)value);
            var count = data.Count;
            if (count >= 4 && data[count - 4] == '\r' && data[count - 3] == '\n' &&
                data[count - 2] == '\r' && data[count - 1] == '\n')
            {
                return data.ToArray();
            }
        }

        return data.ToArray();
    }

    private static byte[] ReadBody(Stream stream, byte[] head, int start, int length)
    {
        var body = new List<byte>();
        for (var i = start; i < head.Length; i++)
        {
            body.Add(head[i]);
        }

        while (body.Count < length)
        {
            var value = stream.ReadByte();
            if (value < 0)
            {
                break;
            }

            body.Add((byte)value);
        }

        return body.ToArray();
    }

    private static int IndexOf(byte[] data, string needle)
    {
        var pattern = Encoding.ASCII.GetBytes(needle);
        for (var i = 0; i + pattern.Length <= data.Length; i++)
        {
            var match = true;
            for (var j = 0; j < pattern.Length; j++)
            {
                if (data[i + j] != pattern[j])
                {
                    match = false;
                    break;
                }
            }

            if (match)
            {
                return i;
            }
        }

        return -1;
    }

    private static void Respond(Stream stream, int status, string? body,
        string contentType = "application/json", params (string Name, string Value)[] extra)
    {
        RespondRaw(stream, status, Encoding.UTF8.GetBytes(body ?? string.Empty), contentType, extra);
    }

    private static void RespondRaw(Stream stream, int status, byte[] payload,
        string contentType = "application/json", params (string Name, string Value)[] extra)
    {
        var head = new StringBuilder();
        head.Append("HTTP/1.1 ").Append(status).Append(' ').Append(Reason(status)).Append("\r\n");
        head.Append("Content-Type: ").Append(contentType).Append("\r\n");
        head.Append("Content-Length: ").Append(payload.Length).Append("\r\n");
        head.Append("Connection: close\r\n");
        foreach (var (name, value) in extra)
        {
            head.Append(name).Append(": ").Append(value).Append("\r\n");
        }

        head.Append("\r\n");
        var headBytes = Encoding.ASCII.GetBytes(head.ToString());
        stream.Write(headBytes, 0, headBytes.Length);
        stream.Write(payload, 0, payload.Length);
        stream.Flush();
    }

    private static string Reason(int status) => status switch
    {
        200 => "OK",
        201 => "Created",
        302 => "Found",
        404 => "Not Found",
        _ => "OK",
    };

    private static string Quote(string? value) =>
        value == null ? "null" : "\"" + value.Replace("\\", "\\\\").Replace("\"", "\\\"") + "\"";
}
