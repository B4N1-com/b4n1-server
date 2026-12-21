/** Typed surface of the b4n1-server Node SDK. */

export declare class ServerError extends Error {
  code: string;
  detail: string;
}

export declare class ResolveError extends Error {}

export declare class Response {
  status: number;
  headers: Record<string, string | string[] | undefined>;
  body: Buffer;
  readonly text: string;
  json(): unknown;
  header(name: string): string | string[] | undefined;
}

export interface ClientOptions {
  timeout?: number;
  token?: string | null;
}

export declare class Client {
  baseUrl: string;
  timeout: number;
  token: string | null;
  constructor(baseUrl: string, options?: ClientOptions);
  request(
    method: string,
    path: string,
    body?: string | Buffer | object | null,
    headers?: Record<string, string>
  ): Promise<Response>;
  get(path: string, headers?: Record<string, string>): Promise<Response>;
  post(path: string, body?: string | Buffer | object | null, headers?: Record<string, string>): Promise<Response>;
  put(path: string, body?: string | Buffer | object | null, headers?: Record<string, string>): Promise<Response>;
  delete(path: string, headers?: Record<string, string>): Promise<Response>;
  head(path: string, headers?: Record<string, string>): Promise<Response>;
}

export interface ServerProcessOptions {
  host?: string;
  port: number;
  env?: Record<string, string>;
  cwd?: string;
  readyTimeout?: number;
  routes?: string | object;
  static?: string[];
}

export declare class ServerProcess {
  readonly baseUrl: string;
  readonly pid: number | null;
  exitCode: number | string | undefined;
  constructor(command?: string[] | null, options?: ServerProcessOptions);
  start(): Promise<ServerProcess>;
  stop(grace?: number): Promise<ServerProcess>;
  client(options?: ClientOptions): Client;
  tail(): string;
}

export declare function resolveBinary(version: string): Promise<string>;
export declare function platformKey(platform?: string, arch?: string): string | null;
export declare function assetName(platform: string): string;
export declare function parseSums(text: string): Record<string, string>;
export declare const VERSION: string;
