import importlib.util
import tempfile
import unittest
from pathlib import Path


MODULE_PATH = Path(__file__).with_name("make_gif.py")
SPEC = importlib.util.spec_from_file_location("make_gif", MODULE_PATH)
make_gif = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(make_gif)


class ProjectPathTests(unittest.TestCase):
    def test_accepts_paths_inside_project_root(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            target = make_gif.project_path("scratch/frames.txt", root)

            self.assertEqual(root / "scratch" / "frames.txt", target)

    def test_rejects_path_outside_project_root(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory) / "project"
            root.mkdir()

            with self.assertRaises(ValueError):
                make_gif.project_path("../../outside.txt", root)

    def test_rejects_symlink_escaping_project_root(self):
        with tempfile.TemporaryDirectory() as directory:
            parent = Path(directory)
            root = parent / "project"
            root.mkdir()
            outside = parent / "outside.txt"
            outside.touch()
            (root / "escape.txt").symlink_to(outside)

            with self.assertRaises(ValueError):
                make_gif.project_path("escape.txt", root)

    def test_load_frames_preserves_event_color_tags(self):
        with tempfile.TemporaryDirectory() as directory:
            frames_path = Path(directory) / "frames.txt"
            frames_path.write_text(
                "FRAME 120\nW\twarning\nF\tfailure\nR\tselected\nEND\n",
                encoding="utf-8",
            )

            self.assertEqual(
                [(120, [(False, make_gif.WARNING, "warning"), (False, make_gif.FAILURE, "failure"), (True, None, "selected")])],
                make_gif.load_frames(frames_path),
            )


if __name__ == "__main__":
    unittest.main()
