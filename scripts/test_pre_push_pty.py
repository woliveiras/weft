import sys
import unittest

from pre_push_pty import PROMPT, drive_review


class ReviewTerminalTest(unittest.TestCase):
    def test_times_out_when_no_prompt_arrives(self):
        output = bytearray()
        command = [sys.executable, "-c", "import signal; signal.pause()"]

        with self.assertRaisesRegex(TimeoutError, "waiting for the approval prompt"):
            drive_review(command, b"y\n", output, phase_timeout=1)

    def test_times_out_when_command_stalls_after_response(self):
        code = (
            "import signal\n"
            f"print({PROMPT.decode()!r}, flush=True)\n"
            "assert input() == 'y'\n"
            "print('response received', flush=True)\n"
            "signal.pause()\n"
        )
        output = bytearray()

        with self.assertRaisesRegex(TimeoutError, "waiting for the command exit"):
            drive_review([sys.executable, "-c", code], b"y\n", output, phase_timeout=1)
        self.assertIn(b"response received", output)

    def test_refusal_exit_status_is_preserved(self):
        code = f"print({PROMPT.decode()!r}, flush=True); input(); raise SystemExit(1)"

        status = drive_review([sys.executable, "-c", code], b"n\n", bytearray())

        self.assertEqual(status, 1)


if __name__ == "__main__":
    unittest.main()
