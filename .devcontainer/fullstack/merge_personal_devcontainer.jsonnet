local base = import 'devcontainer.json';
local personal = import '../personal/devcontainer.personal.json';

local mergePatchExt = import './mergePatchExt.libsonnet'

mergePatchExt(base, personal, ["customizations.vscode.extensions"])

// ----

            // 両方のオブジェクトのすべての要素（キーかな？）をforで取得してリストにする。（被りは不要なので消す）（ヘルパー関数に切り出す）
            // オブジェクト内包表記を使い、それぞれに関してonNullの条件を確認して出すか出さないか決める、（条件確認はヘルパー関数に切り出す）（この行の前半部分がtrue節のメインの流れ）
            // 以下が切り出したヘルパー関数での条件
            // patch側にはキーがない->targetの値をそのまま使う、
            // targetにキーがない->patchの値を使う
            // 両方にキーがあるがpatchがnull->onNullに従う（keep->targetの値を使う、set->nullにする）、
            // 両方にキーがありpatch側が非null->merge(path + [key], mergeTarget[k], mergePatch[k])で再帰呼び出し、、、

// 条件・方針

// 関数名は「mergePatchWithArrayConcat」とか。
// 「target: 連結される側のjson、patch: 連結するjson、concatKeys: 文字列配列（空有集合[]ならすべて上書き=std.mergePatchと同じ挙動、具体的なキー名を1つ以上渡すと上書きではなく連結、nullを渡すと全て連結）、ignoreNull: 真偽値（true->上書きする側がnullでもnullで上書きせずに元の値を保持する。デフォルトfalse。）」を受け取る
// 再帰的に確認（concatKeysとignoreNullなどの引数はmergePatchWithArrayConcat自体の動作を決めるもので変わらない、あとは共通処理を内側のスコープに書くため、本当の内部処理のみを関数にしている。）
// 冒頭で引数のチェックバリデーション（`assert std.isHoge(arg) : 'msg'`）;
// 骨組みは再帰関数（再帰する条件はまだ掘れるか。逆に言うと、）
// オブジェクト同士であれば再起呼び出し、
// オブジェクト同士ではないなら、次の条件と処置に従って終了。（再帰杢構造の葉）
// 値がスカラ（文字列、数字、真偽値、null）なら上書きする
// 値が配列だが、concatKeysに該当するキーがなければ、上書き。
// 値が配列で、concatKeysに一致するキー名があるかconcatKeysがnullならば、二つの配列を結合（後ろに追加）。

// 疑問

// 配列の上書き・連結の扱い（空、何かある、nullなどのconcatKeysの状態）についても同じくわからん。
// 比較時、型がそもそも合わない時はどうするのが良いだろうか。
