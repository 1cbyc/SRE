import json
import subprocess
import time
import uuid
from collections.abc import Sequence

PREFIX = f"pykit-smoke-{uuid.uuid4().hex[:10]}"
NETWORK = f"{PREFIX}-net"
POSTGRES = f"{PREFIX}-postgres"
APPLICATION = f"{PREFIX}-app"
IMAGE = f"{PREFIX}:test"


def run(arguments: Sequence[str], *, capture: bool = False) -> str:
    result = subprocess.run(arguments, check=True, text=True, capture_output=capture)
    return result.stdout.strip() if capture else ""


def wait_for_health(container: str, timeout_seconds: float = 45) -> None:
    deadline = time.monotonic() + timeout_seconds
    while time.monotonic() < deadline:
        state = run(
            ["docker", "inspect", "--format", "{{json .State.Health.Status}}", container],
            capture=True,
        )
        if json.loads(state) == "healthy":
            return
        time.sleep(0.5)
    logs = run(["docker", "logs", container], capture=True)
    raise RuntimeError(f"{container} did not become healthy\n{logs}")


def cleanup() -> None:
    subprocess.run(
        ["docker", "rm", "--force", APPLICATION, POSTGRES],
        check=False,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    subprocess.run(
        ["docker", "network", "rm", NETWORK],
        check=False,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    subprocess.run(
        ["docker", "image", "rm", IMAGE],
        check=False,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )


def main() -> None:
    try:
        run(["docker", "build", "--tag", IMAGE, "."])
        run(["docker", "network", "create", NETWORK])
        run(
            [
                "docker",
                "run",
                "--detach",
                "--name",
                POSTGRES,
                "--network",
                NETWORK,
                "--env",
                "POSTGRES_DB=pykit",
                "--env",
                "POSTGRES_USER=pykit",
                "--env",
                "POSTGRES_PASSWORD=smoke-only",
                "--health-cmd",
                "pg_isready -U pykit -d pykit",
                "--health-interval",
                "1s",
                "--health-timeout",
                "3s",
                "--health-retries",
                "20",
                "postgres:17.11-alpine3.23",
            ]
        )
        wait_for_health(POSTGRES)
        run(
            [
                "docker",
                "run",
                "--detach",
                "--name",
                APPLICATION,
                "--network",
                NETWORK,
                "--read-only",
                "--tmpfs",
                "/tmp:rw,noexec,nosuid,size=16m",
                "--env",
                "PYKIT_DATABASE_URL=postgresql://pykit:smoke-only@" + POSTGRES + "/pykit",
                IMAGE,
            ]
        )
        wait_for_health(APPLICATION)
        details = json.loads(run(["docker", "inspect", APPLICATION], capture=True))[0]
        if details["Config"]["User"] != "10001:10001":
            raise RuntimeError("application container is not configured for the expected user")
        if details["HostConfig"]["ReadonlyRootfs"] is not True:
            raise RuntimeError("application container root filesystem is writable")
        print("container became ready as uid 10001 with a read-only root filesystem")
    finally:
        cleanup()


if __name__ == "__main__":
    main()
