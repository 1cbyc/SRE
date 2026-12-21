const port = process.env["TSKIT_PORT"] ?? "8080";
const response = await fetch(`http://127.0.0.1:${port}/health/ready`, {
  signal: AbortSignal.timeout(2_500),
});
if (!response.ok) process.exitCode = 1;
