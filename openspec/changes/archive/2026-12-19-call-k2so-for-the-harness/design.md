# Design

The peer package looks up `K2SO_BIN`, then `k2so` on PATH, and runs `k2so harness ...`. Fork execs that binary with `k2so fork`. Tests use a fake `k2so`.

Notice and ask lines that name `k2so harness read` are examples of text the harness types. tesseract still stores none of that text.
