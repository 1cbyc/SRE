const response = await fetch("http://127.0.0.1:8080/health", { signal: AbortSignal.timeout(1000) });
if (!response.ok) process.exit(1);
