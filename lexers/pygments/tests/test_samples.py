"""Tests the comparison itself, so that a lexer cannot pass by accident."""

import unittest

from samples import Sample, Shortfall, compare_classes, parse_tokens, read_samples

SAMPLE = Sample(
    "s",
    "ab: c\r\n",
    parse_tokens("# a comment\n1\t1\tab\tjump-label\toptional\n1\t5\tc\tnumber\n"),
)
LABEL = [["jump-label", "jump-label", "plain", "plain", "number"]]
WRONG = [["jump-label", "jump-label", "operator", "plain", "plain"]]
COLON = "s:1:3: ':' is operator, want plain"
C = "s:1:5: 'c' is plain, want number"


class CompareClasses(unittest.TestCase):
    def test_the_shared_samples_are_read(self) -> None:
        self.assertGreaterEqual(len(read_samples()), 13)

    def test_the_classes_of_the_list_pass(self) -> None:
        self.assertEqual(compare_classes(SAMPLE, LABEL, []), [])

    def test_an_optional_label_passes_as_a_parameter(self) -> None:
        parameter = [["parameter", "parameter", "plain", "plain", "number"]]
        self.assertEqual(compare_classes(SAMPLE, parameter, []), [])

    def test_white_space_may_have_any_class(self) -> None:
        spaced = [["jump-label", "jump-label", "plain", "number", "number"]]
        self.assertEqual(compare_classes(SAMPLE, spaced, []), [])

    def test_every_other_difference_fails(self) -> None:
        self.assertEqual(compare_classes(SAMPLE, WRONG, []), [COLON, C])

    def test_a_listed_shortfall_passes_and_only_that_one(self) -> None:
        self.assertEqual(compare_classes(SAMPLE, WRONG, [Shortfall("s", 1, 3, "operator")]), [C])

    def test_a_listed_shortfall_that_no_longer_happens_fails(self) -> None:
        self.assertEqual(
            compare_classes(SAMPLE, LABEL, [Shortfall("s", 1, 3, "operator")]),
            ["s:1:3: the listed shortfall to operator no longer happens"],
        )

    def test_a_line_with_a_missing_character_fails(self) -> None:
        self.assertEqual(compare_classes(SAMPLE, [LABEL[0][:4]], []), ["s:1: 4 classes for 5 characters"])


if __name__ == "__main__":
    unittest.main()
