import tempfile
import unittest
from pathlib import Path
from zipfile import ZipFile

import build


class ToolkitBuildTest(unittest.TestCase):
    def test_every_bundle_contains_the_served_skills(self):
        skills = build.KIT.parents[3] / 'next/products/hack/web/static/skills'
        expected = {p.relative_to(skills).as_posix(): p.read_bytes()
                    for p in skills.rglob('*') if p.is_file()}
        with tempfile.TemporaryDirectory() as tmp:
            build.main(skills, Path(tmp))
            archives = list(Path(tmp).glob('*.zip'))
            self.assertEqual(len(archives), 4)
            for path in archives:
                with self.subTest(bundle=path.name), ZipFile(path) as z:
                    actual = {name.split('skills/', 1)[1]: z.read(name)
                              for name in z.namelist() if 'skills/' in name}
                    self.assertEqual(actual.keys(), expected.keys())
                    for name in expected:
                        self.assertEqual(actual[name], expected[name], name)


if __name__ == '__main__':
    unittest.main()
