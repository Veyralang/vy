# Getting Started with Veyra

1. Build the `veyra` CLI:
   ```bash
   make build
   ```
2. Verify your environment:
   ```bash
   ./bin/veyra doctor
   ```
3. Run an example:
   ```bash
   ./bin/veyra run examples/hello_world/main.vy
   ```
4. Create a new project:
   ```bash
   ./bin/veyra new my_app
   cd my_app
   ../bin/veyra run src/main.vy
   ../bin/veyra test
   ```
