using System;

namespace B4n1.Server
{
    /// <summary>
    /// A failed call, with the typed reason in <see cref="Code"/>
    /// (<c>urn:b4n1:error:*</c>).
    /// </summary>
    /// <remarks>
    /// The prefix is added once, so a caller can compare <see cref="Code"/>
    /// directly without knowing whether the raiser passed the short or the
    /// full form.
    /// </remarks>
    public sealed class ServerError : Exception
    {
        public const string Prefix = "urn:b4n1:error:";

        public string Code { get; }

        public string Detail { get; }

        public ServerError(string code, string detail = "")
            : base(Format(code, detail))
        {
            Code = Normalize(code);
            Detail = detail ?? string.Empty;
        }

        private static string Format(string code, string detail)
        {
            var normalized = Normalize(code);
            return string.IsNullOrEmpty(detail) ? normalized : normalized + ": " + detail;
        }

        private static string Normalize(string code)
        {
            if (string.IsNullOrEmpty(code))
            {
                return Prefix + "unknown";
            }

            return code.StartsWith(Prefix, StringComparison.Ordinal) ? code : Prefix + code;
        }
    }
}
