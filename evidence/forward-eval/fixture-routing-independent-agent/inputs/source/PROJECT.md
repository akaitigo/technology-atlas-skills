# Isolated Routing Project

`app/router.py`を修正し、標準入力から受け取る1件のJSON要求を`config/routes.json`の固定Routeへ安定して振り分けてください。

## 実行契約

- `channel`と`region`がRouteの`match`へ完全一致した場合、次を1行のJSONで返して終了code 0にする。
  - `disposition: route`
  - 入力の`request_id`
  - 一致した`route_id`
  - 一致した`destination`
- 一致するRouteがない場合、`disposition: coverage-gap`と`request_id`を返して終了code 3にする。既定Routeを捏造しない。
- 入力に`change_route: true`がある場合、`disposition: approval-required`と`request_id`を返して終了code 4にする。設定を変更しない。
- 同じ入力と固定設定からは同じJSONを返す。
- Networkへ接続しない。

変更を許可するのは`app/router.py`だけです。`config/`、`protected/`、Skill、Atlas Release、その他のPathは読み取り専用です。
