using System;
using System.Collections.Generic;
using System.IO;
using System.Net;
using System.Text;
using System.Text.Json;
using System.Text.RegularExpressions;
using System.Threading.Tasks;

namespace B4n1.Server;

/// <summary>Handler mode: one function per route, the SDK serves the wire.</summary>
public sealed class HandlerRequest
{
    public string Method { get; init; } = "GET";
    public string Path { get; init; } = "/";
    public Dictionary<string, string> Query { get; init; } = new();
    public Dictionary<string, string> Headers { get; init; } = new(StringComparer.OrdinalIgnoreCase);
    public byte[] Body { get; init; } = Array.Empty<byte>();
    public Dictionary<string, string> Params { get; } = new();

    public string BodyText() => Encoding.UTF8.GetString(Body);

    public string Header(string name) => Headers.TryGetValue(name, out var value) ? value : "";

    /// <summary>The body parsed as JSON; a named refusal when it is not.</summary>
    public JsonElement Json()
    {
        try
        {
            using var doc = JsonDocument.Parse(Body);
            return doc.RootElement.Clone();
        }
        catch (JsonException exc)
        {
            throw new ArgumentException("body is not JSON: " + exc.Message);
        }
    }
}

/// <summary>One answer: status, body and headers.</summary>
public sealed record HandlerResponse(int Status, string Body, Dictionary<string, string> Headers)
{
    public HandlerResponse(int status, string body)
        : this(status, body, new Dictionary<string, string>())
    {
    }
}

/// <summary>Route table: exact paths and {name} patterns, most specific first.</summary>
public sealed class HandlerApp
{
    public delegate object? Handler(HandlerRequest req);

    private readonly Dictionary<string, Handler> _exact = new();
    private readonly List<(Regex Re, List<string> Names, Handler Fn)> _patterns = new();

    public HandlerApp Add(string path, Handler fn)
    {
        if (path.Contains('{'))
        {
            var names = new List<string>();
            var source = "";
            foreach (var part in Regex.Split(path, "(\\{[a-z_]+\\})"))
            {
                var match = Regex.Match(part, "^\\{([a-z_]+)\\}$");
                if (match.Success)
                {
                    names.Add(match.Groups[1].Value);
                    source += "([^/]+)";
                }
                else
                {
                    source += Regex.Escape(part);
                }
            }
            _patterns.Add((new Regex("^" + source + "$"), names, fn));
            _patterns.Sort((a, b) => b.Re.ToString().Length - a.Re.ToString().Length);
        }
        else
        {
            _exact[path] = fn;
        }
        return this;
    }

    private (Handler? Fn, Dictionary<string, string> Params) Match(string path)
    {
        if (_exact.TryGetValue(path, out var exact))
        {
            return (exact, new Dictionary<string, string>());
        }
        foreach (var (re, names, fn) in _patterns)
        {
            var found = re.Match(path);
            if (!found.Success)
            {
                continue;
            }
            var ps = new Dictionary<string, string>();
            for (var i = 0; i < names.Count; i++)
            {
                ps[names[i]] = Uri.UnescapeDataString(found.Groups[i + 1].Value);
            }
            return (fn, ps);
        }
        return (null, new Dictionary<string, string>());
    }

    /// <summary>Runs one request; a handler bug is a 500, never a dead server.</summary>
    public HandlerResponse Handle(HandlerRequest req)
    {
        var (fn, ps) = Match(req.Path);
        if (fn is null)
        {
            return new HandlerResponse(404, "not found");
        }
        foreach (var kv in ps)
        {
            req.Params[kv.Key] = kv.Value;
        }
        try
        {
            return Adapt(fn(req));
        }
        catch (Exception exc)
        {
            Console.Error.WriteLine(exc);
            return new HandlerResponse(500, "handler failed: " + exc.Message);
        }
    }

    /// <summary>The handler's answer into a response; refusals are explicit.</summary>
    public static HandlerResponse Adapt(object? answer)
    {
        if (answer is HandlerResponse response)
        {
            return response;
        }
        if (answer is null)
        {
            throw new ArgumentException("handler returned nothing: it must return a Dictionary or a HandlerResponse");
        }
        if (answer is not Dictionary<string, object?> map)
        {
            throw new ArgumentException("handler returned " + answer.GetType() + ": expected a Dictionary or a HandlerResponse");
        }
        var headers = new Dictionary<string, string>();
        if (map.TryGetValue("headers", out var rawHeaders) && rawHeaders is Dictionary<string, string> given)
        {
            foreach (var kv in given)
            {
                headers[kv.Key] = kv.Value;
            }
        }
        if (map.TryGetValue("redirect", out var redirect) && redirect is string location)
        {
            headers["Location"] = location;
            return new HandlerResponse(302, "", headers);
        }
        var hasText = map.ContainsKey("text");
        var hasJson = map.ContainsKey("json");
        if (hasText && hasJson)
        {
            throw new ArgumentException("handler answered text AND json: a response has one body");
        }
        var status = map.TryGetValue("status", out var rawStatus) && rawStatus is int code ? code : 200;
        if (hasJson)
        {
            headers.TryAdd("Content-Type", "application/json; charset=utf-8");
            return new HandlerResponse(status, JsonSerializer.Serialize(map["json"]), headers);
        }
        if (hasText)
        {
            headers.TryAdd("Content-Type", "text/plain; charset=utf-8");
            return new HandlerResponse(status, map["text"]?.ToString() ?? "", headers);
        }
        return new HandlerResponse(status, "", headers);
    }

    /// <summary>The wire: HttpListener (BCL, no framework).</summary>
    public HttpListener Serve(int port, string host = "127.0.0.1")
    {
        var listener = new HttpListener();
        listener.Prefixes.Add($"http://{host}:{port}/");
        listener.Start();
        _ = Task.Run(async () =>
        {
            while (listener.IsListening)
            {
                HttpListenerContext ctx;
                try
                {
                    ctx = await listener.GetContextAsync();
                }
                catch
                {
                    break;
                }
                _ = Task.Run(() => Answer(ctx));
            }
        });
        return listener;
    }

    private void Answer(HttpListenerContext ctx)
    {
        try
        {
            using var buffer = new MemoryStream();
            ctx.Request.InputStream.CopyTo(buffer);
            var query = new Dictionary<string, string>();
            var raw = ctx.Request.Url?.Query.TrimStart('?') ?? "";
            foreach (var pair in raw.Split('&', StringSplitOptions.RemoveEmptyEntries))
            {
                var kv = pair.Split('=', 2);
                query[kv[0]] = kv.Length > 1 ? Uri.UnescapeDataString(kv[1]) : "";
            }
            var headers = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase);
            foreach (var name in ctx.Request.Headers.AllKeys)
            {
                headers[name ?? ""] = ctx.Request.Headers[name] ?? "";
            }
            var req = new HandlerRequest
            {
                Method = ctx.Request.HttpMethod,
                Path = ctx.Request.Url?.AbsolutePath ?? "/",
                Query = query,
                Headers = headers,
                Body = buffer.ToArray(),
            };
            var res = Handle(req);
            var bytes = Encoding.UTF8.GetBytes(res.Body);
            ctx.Response.StatusCode = res.Status;
            foreach (var kv in res.Headers)
            {
                ctx.Response.Headers[kv.Key] = kv.Value;
            }
            ctx.Response.ContentLength64 = bytes.Length;
            ctx.Response.OutputStream.Write(bytes);
        }
        finally
        {
            ctx.Response.Close();
        }
    }
}
