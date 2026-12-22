namespace B4n1.Server
{
    /// <summary>Identity of this wrapper on the wire.</summary>
    public static class SdkInfo
    {
        /// <summary>The SDK version. `sdk bump` rewrites it with the crate version.</summary>
        public const string Version = "0.1.1";

        public const string UserAgent = "b4n1-server-cs/" + Version;
    }
}
