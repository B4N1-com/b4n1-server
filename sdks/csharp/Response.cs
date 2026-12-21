using System;
using System.Collections.Generic;
using System.Text;
using System.Text.Json;

namespace B4n1.Server
{
    /// <summary>
    /// One answer from the server: status, headers and the raw body.
    /// </summary>
    /// <remarks>
    /// A 3xx, 4xx or 5xx is a real answer, not an exception: the caller decides
    /// what it means. Only a failure to speak HTTP at all raises
    /// <see cref="ServerError"/>.
    /// </remarks>
    public sealed class Response
    {
        private readonly Dictionary<string, string> _headers;

        public Response(int status, IDictionary<string, string> headers, byte[] body)
        {
            Status = status;
            Body = body ?? Array.Empty<byte>();
            _headers = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase);
            if (headers != null)
            {
                foreach (var pair in headers)
                {
                    _headers[pair.Key] = pair.Value;
                }
            }
        }

        public int Status { get; }

        public byte[] Body { get; }

        public int Length => Body.Length;

        public string Text => Encoding.UTF8.GetString(Body);

        public string? Header(string name) =>
            _headers.TryGetValue(name, out var value) ? value : null;

        /// <summary>The body parsed as a JSON tree.</summary>
        public JsonElement Json()
        {
            try
            {
                using var document = JsonDocument.Parse(Body);
                return document.RootElement.Clone();
            }
            catch (JsonException exc)
            {
                throw new ServerError("invalid-json", exc.Message);
            }
        }

        /// <summary>The body deserialized into <typeparamref name="T"/>.</summary>
        public T? Json<T>()
        {
            try
            {
                return JsonSerializer.Deserialize<T>(Body);
            }
            catch (JsonException exc)
            {
                throw new ServerError("invalid-json", exc.Message);
            }
        }
    }
}
