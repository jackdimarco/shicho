interface GoInstance {
  readonly importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

interface GoConstructor {
  new (): GoInstance;
}

interface ShichoWasmBridge {
  info(): string;
  dispatch(reqJson: string): string;
}

interface WorkerGlobalScopeExt {
  Go?: GoConstructor;
  ShichoWasm?: ShichoWasmBridge;
}

interface WorkerRequest {
  readonly id: number;
  readonly payload: string;
}

interface WorkerResponse {
  readonly id: number;
  readonly raw?: string;
  readonly error?: string;
}

const workerGlobal = globalThis as unknown as WorkerGlobalScopeExt;

let readyPromise: Promise<ShichoWasmBridge> | null = null;

async function bootWasm(): Promise<ShichoWasmBridge> {
  if (!workerGlobal.Go) {
    const execUrl = new URL("/wasm_exec.js", self.location.origin).href;
    await import(/* @vite-ignore */ execUrl);
  }
  const GoCtor = workerGlobal.Go;
  if (!GoCtor) {
    throw new Error("Go WASM runtime failed to load");
  }

  const go = new GoCtor();
  const wasmUrl = new URL("/shicho.wasm", self.location.origin).href;
  const response = await fetch(wasmUrl);
  if (!response.ok) {
    throw new Error(`failed to fetch shicho.wasm (${String(response.status)})`);
  }

  let instance: WebAssembly.Instance;
  if (
    typeof WebAssembly.instantiateStreaming === "function" &&
    response.headers.get("content-type")?.includes("application/wasm")
  ) {
    const result = await WebAssembly.instantiateStreaming(
      response,
      go.importObject,
    );
    instance = result.instance;
  } else {
    const bytes = await response.arrayBuffer();
    const result = await WebAssembly.instantiate(bytes, go.importObject);
    instance = result.instance;
  }

  void go.run(instance).catch((err: unknown) => {
    readyPromise = null;
    console.error("shicho.wasm exited unexpectedly", err);
  });

  if (!workerGlobal.ShichoWasm) {
    throw new Error("ShichoWasm bridge was not registered");
  }
  return workerGlobal.ShichoWasm;
}

function ensureReady(): Promise<ShichoWasmBridge> {
  if (!readyPromise) {
    readyPromise = bootWasm().catch((err: unknown) => {
      readyPromise = null;
      throw err;
    });
  }
  return readyPromise;
}

self.addEventListener("message", (event: MessageEvent<WorkerRequest>) => {
  const { id, payload } = event.data;
  void ensureReady()
    .then((bridge) => {
      const raw = payload === "warmup" ? "{}" : bridge.dispatch(payload);
      const reply: WorkerResponse = { id, raw };
      self.postMessage(reply);
    })
    .catch((err: unknown) => {
      const message = err instanceof Error ? err.message : String(err);
      const reply: WorkerResponse = { id, error: message };
      self.postMessage(reply);
    });
});
