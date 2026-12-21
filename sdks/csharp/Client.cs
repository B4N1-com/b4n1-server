using System;
using System.Collections.Generic;
using System.Net.Http;
using System.Text;
using System.Text.Json;
using System.Threading;
using System.Threading.Tasks;

namespace B4n1.Server
{
    /// <summary>
    /// HTTP client for an application served by b4n1-server.
    /// </summary>
    /// <remarks>
    /// b4n1-server is a link-time library: it ships no binary, so what this
    /// client talks to is the application the user built with it.
    ///
    /// Redirects are NOT followed: the server decides status and
    /// <c>Location</c>, and a client that hides them cannot report what the
    /// server actually answered.
    /// </remarks>
    public sealed class Client : IDisposable
    {
        private readonly HttpClient _http;

        public Client(string baseUrl)
        {
            if (string.IsNullOrEmpty(baseUrl) ||
                (!baseUrl.StartsWith("http://", StringComparison.OrdinalIgnoreCase) &&
                 !baseUrl.StartsWith("https://", StringComparison.OrdinalIgnoreCase)))
            {
                throw new ServerError("bad-base-url", baseUrl ?? "null");
            }

            BaseUrl = baseUrl.TrimEnd('/');
            Timeout = TimeSpan.FromSeconds(10);
            _http = new HttpClient(new HttpClientHandler { AllowAutoRedirect = false })
            {
                Timeout = System.Threading.Timeout.InfiniteTimeSpan,
            };
        }

        public string BaseUrl { get; }

        public TimeSpan Timeout { get; set; }

        public string? Token { get; set; }

        public async Task<Response> RequestAsync(
            HttpMethod method, string path, object? body = null,
            IDictionary<string, string>? headers = null)
        {
            var target = string.IsNullOrEmpty(path) || path.StartsWith("/", StringComparison.Ordinal)
                ? path ?? string.Empty
                : "/" + path;
            using var cancellation = new CancellationTokenSource(Timeout);
            using var request = new HttpRequestMessage(method, BaseUrl + target);
            request.Headers.TryAddWithoutValidation("User-Agent", SdkInfo.UserAgent);
            if (!string.IsNullOrEmpty(Token))
            {
                request.Headers.TryAddWithoutValidation("Authorization", "Bearer " + Token);
            }

            if (headers != null)
            {
                foreach (var pair in headers)
                {
                    if (pair.Key.Equals("Content-Type", StringComparison.OrdinalIgnoreCase))
                    {
                        continue;
                    }

                    request.Headers.TryAddWithoutValidation(pair.Key, pair.Value);
                }
            }

            if (body != null)
            {
                request.Content = new ByteArrayContent(Encode(body));
                var contentType = headers != null && headers.TryGetValue("Content-Type", out var given)
                    ? given
                    : "application/json";
                request.Content.Headers.TryAddWithoutValidation("Content-Type", contentType);
            }

            HttpResponseMessage answer;
            byte[] payload;
            try
            {
                answer = await _http.SendAsync(request, cancellation.Token).ConfigureAwait(false);
                payload = await answer.Content.ReadAsByteArrayAsync(cancellation.Token).ConfigureAwait(false);
            }
            catch (Exception exc) when (exc is HttpRequestException || exc is OperationCanceledException)
            {
                throw new ServerError("transport", exc.Message);
            }

            using (answer)
            {
                var received = new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase);
                foreach (var header in answer.Headers)
                {
                    received[header.Key] = string.Join(", ", header.Value);
                }

                foreach (var header in answer.Content.Headers)
                {
                    received[header.Key] = string.Join(", ", header.Value);
                }

                return new Response((int)answer.StatusCode, received, payload);
            }
        }

        public Task<Response> GetAsync(string path) =>
            RequestAsync(HttpMethod.Get, path);

        public Task<Response> PostAsync(string path, object? body = null) =>
            RequestAsync(HttpMethod.Post, path, body);

        public Task<Response> PutAsync(string path, object? body = null) =>
            RequestAsync(HttpMethod.Put, path, body);

        public Task<Response> DeleteAsync(string path) =>
            RequestAsync(HttpMethod.Delete, path);

        public Task<Response> HeadAsync(string path) =>
            RequestAsync(HttpMethod.Head, path);

        public void Dispose() => _http.Dispose();

        private static byte[] Encode(object body)
        {
            switch (body)
            {
                case byte[] bytes:
                    return bytes;
                case string text:
                    return Encoding.UTF8.GetBytes(text);
                default:
                    try
                    {
                        return JsonSerializer.SerializeToUtf8Bytes(body);
                    }
                    catch (JsonException exc)
                    {
                        throw new ServerError("invalid-body", exc.Message);
                    }
            }
        }
    }
}
