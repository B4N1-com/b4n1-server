# Examples

Four runnable programs, no dependencies. Each one exists to answer a concrete
question, not to decorate the repository.

| Example | Question it answers | Run |
|---|---|---|
| `star-api/` | What does a **complete API in B4N1Lang** answer, served by b4n1-server? | `bash examples/star-api/verify.sh` (routes, path capture, JSON write, static, branded 404) |
| `product_demo.rs` | What does the **whole framework surface** answer? | `bash scripts/demo.sh` (drives it and checks 8/8) |
| `bench_server.rs` | What does the server cost in its **own process**? | `cargo run --release --example bench_server -- 127.0.0.1:18793` |
| `loadgen.rs` | What throughput does a client see over a real socket? | `cargo run --release --example loadgen -- --conns 16 --requests 2000` |
| `serve_file.rs` | What does a real page cost, byte for byte? | `cargo run --release --example serve_file -- /tmp/page.html 127.0.0.1:8650` |

## Why the benchmark is two programs

`bench_server` serves; `loadgen` measures from a **different process**. Measuring
a server from inside its own process shares the allocator and the scheduler slot
with the client, which flatters whichever side runs first. `scripts/bench.sh`
drives both and publishes the median of several repetitions, with the machine and
the load average written next to the number.

`loadgen` also counts only **delivered** responses: counting attempts would let a
server that drops half the requests look twice as fast as it is.

## Running the whole benchmark

```bash
bash scripts/bench.sh
```

The numbers land in `benches/RESULTS.md`, with their date. A number without a
date is not evidence.
