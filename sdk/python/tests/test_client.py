import json
import unittest

from openwebhands.client import BrowserClient, _extract_text


class ExtractTextTests(unittest.TestCase):
    def test_none_returns_empty_text(self):
        self.assertEqual(_extract_text(None), "")

    def test_text_content_blocks_are_joined(self):
        result = {
            "content": [
                {"type": "text", "text": "first"},
                {"type": "image", "data": "ignored"},
                {"type": "text", "text": "second"},
            ]
        }
        self.assertEqual(_extract_text(result), "first\nsecond")

    def test_non_text_result_is_json_encoded(self):
        result = {"structuredContent": {"ok": True}}
        self.assertEqual(_extract_text(result), json.dumps(result))


class ConvenienceWrapperTests(unittest.TestCase):
    def setUp(self):
        self.client = BrowserClient()
        self.calls = []
        self.client.call_tool = lambda name, arguments=None: (
            self.calls.append((name, arguments)) or "ok"
        )

    def test_look_uses_current_observation_tool(self):
        self.client.browser_look(query="Sign in")
        self.assertEqual(self.calls[-1], ("browser_look", {"mode": "compact", "query": "Sign in"}))

    def test_browser_map_is_compatibility_alias(self):
        self.client.browser_map()
        self.assertEqual(self.calls[-1], ("browser_look", {"mode": "compact"}))

    def test_click_and_fill_accept_visible_names(self):
        self.client.browser_click(target="次へ")
        self.client.browser_fill(target="お名前", value="山田花子")
        self.assertEqual(self.calls[0], ("browser_click", {"target": "次へ"}))
        self.assertEqual(self.calls[1], ("browser_fill", {"target": "お名前", "value": "山田花子"}))

    def test_legacy_handle_calls_remain_supported(self):
        self.client.browser_click("3")
        self.client.browser_fill("4", "value")
        self.assertEqual(self.calls[0], ("browser_click", {"handle": "3"}))
        self.assertEqual(self.calls[1], ("browser_fill", {"handle": "4", "value": "value"}))


if __name__ == "__main__":
    unittest.main()
