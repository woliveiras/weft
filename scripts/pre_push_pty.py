"""Drive a review command through a real terminal for the pre-push fixture."""

import errno
import os
import pty
import select
import signal
import sys
import time


PROMPT = b"Approve the displayed commits? [y/N]"
RESPONSES = {
    "blank": b"\n",
    "no": b"n\n",
    "invalid": b"unexpected\n",
    "eof": b"\x04",
    "yes": b"y\n",
    "uppercase-yes": b"Y\n",
}


def drive_review(command, response, output, phase_timeout=5):
    pid, terminal = pty.fork()
    if pid == 0:
        try:
            os.execvp(command[0], command)
        except OSError as error:
            os.write(2, f"Cannot start the review command: {error}\n".encode())
            os._exit(127)

    status = None
    terminal_open = True
    sent_response = False
    deadline = time.monotonic() + phase_timeout
    try:
        while terminal_open or status is None:
            if status is None:
                finished, wait_status = os.waitpid(pid, os.WNOHANG)
                if finished:
                    status = os.waitstatus_to_exitcode(wait_status)
            if not terminal_open and status is not None:
                break

            remaining = deadline - time.monotonic()
            if remaining <= 0:
                phase = "command exit after the response" if sent_response else "approval prompt"
                raise TimeoutError(f"timed out waiting for the {phase}")
            if not terminal_open:
                time.sleep(min(0.02, remaining))
                continue
            if not select.select([terminal], [], [], remaining)[0]:
                continue

            try:
                chunk = os.read(terminal, 4096)
            except OSError as error:
                if error.errno != errno.EIO:
                    raise
                # Linux can report a closed PTY as EIO; macOS returns EOF.
                chunk = b""
            if not chunk:
                terminal_open = False
                continue
            output.extend(chunk)
            if not sent_response and PROMPT in output:
                os.write(terminal, response)
                sent_response = True
                deadline = time.monotonic() + phase_timeout

        if not sent_response:
            raise RuntimeError(f"command exited with status {status} before the approval prompt")
        return status
    finally:
        if status is None or terminal_open:
            # fork() gives the review command its own session and process group.
            try:
                os.killpg(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
        if status is None:
            os.waitpid(pid, 0)
        os.close(terminal)


def main():
    name, *command = sys.argv[1:]
    output = bytearray()
    try:
        return drive_review(command, RESPONSES[name], output)
    except TimeoutError as error:
        print(f"{name}: {error}", file=sys.stderr)
        return 124
    except (OSError, RuntimeError) as error:
        print(f"{name}: {error}", file=sys.stderr)
        return 125
    finally:
        sys.stdout.buffer.write(output)


if __name__ == "__main__":
    sys.exit(main())
