# 色付けの終わらないコードブロック

どのブロックも、色付けの部品に誤りがあり、終わらないか失敗する書き方を含む。文書はすぐに開き、下の段落まで見える。

1 つ目は `jungle`（Garmin の設定ファイル）である。色を付けずに出す。

```jungle
round.sourcePath = source;source-round
' 端末ごとの設定
```

2 つ目は `squid` である。色を付けずに出す。

```squid
http_port 3128
::|
```

3 つ目は `yang` で、注釈の中に `/*` がある。色付けに失敗するので、このブロックだけを色を付けずに出す。

```yang
/* 注釈の中の /* 記号 */
leaf name { type string; }
```

4 つ目も `yang` である。失敗しないので、色が付く。

```yang
leaf name { type string; }
```

5 つ目は `sml` で、名前の無い `exception` がある。色が付く。

```sml
exception (* 名前は後で決める *)
val x = 1
```

ここまで見えれば、文書は最後まで開けている。
