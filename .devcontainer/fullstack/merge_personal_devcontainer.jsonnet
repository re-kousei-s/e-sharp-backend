local base = import 'devcontainer.json';
local personal = import '../personal/devcontainer.personal.json';


// 配列を結合するかなどを指定することができるmergePatchの拡張版の関数
//
// target: object 連結される側json
// patch: object 連結する側json
// concatPaths: string[] | null=[] 配列を結合するかの制御
//     [] 空配列（`[]`）ならすべて上書き（std.mergePatchと同じ挙動）
//     具体的なパスの配列 パスを1つ以上渡すと対象の場合上書きではなく連結。現状、パスの先頭の固定と`.`を含むキー名には対応していない。
//     null 全ての配列が連結
// onNull: string='delete' patch側の値がnullだったときの挙動を管理する擬似的なEnum
//     "delete" キーごと消す（std.mergePatchと同じ挙動）
//     "keep" target側の値にする
//     "set" nullを値にする。
// failOnTypeMismatch: bool=false target側とpatch側の同一キーの値の型が不一致の場合に、エラーで終了する（手順を示すmsgあり）か、暗黙的に上書きするかどうか。
local mergePatchExt(target, patch, concatPaths=[], onNull='delete', failOnTypeMismatch=false) =
    // バリデーション
    assert std.isObject(target) : '`target` must be an object, got ' + std.type(target);
    assert std.isObject(patch) : '`patch` must be an object, got ' + std.type(patch);
    assert concatPaths == null || (std.isArray(concatPaths) && std.all([std.isString(concatPath) for concatPath in concatPaths])) : '`concatPaths` must be null or an array of string, got ' + std.type(concatPaths);
    assert std.member(['delete', 'keep', 'set'], onNull) : "`onNull` must be one of 'delete', 'keep', 'set', got " + std.type(onNull) + ', value: ' + std.toString(onNull);
    assert std.isBoolean(failOnTypeMismatch) : '`failOnTypeMismatch` must be a boolean, got ' + std.type(failOnTypeMismatch);

    // 関数定義

    // 対象のパスが指定されたパスの末尾に一致するかどうか
    local pathMatches(path, concatPath) = 
        local concatPathArr = std.split(concatPath, '.');
        local concatPathLength = std.length(concatPathArr);
        local pathLength = std.length(path);

        if concatPathLength > pathLength then false
        else std.slice(path, pathLength - concatPathLength, pathLength, 1) == concatPathArr;

    // 対象の配列が連結すべきかの判定を、キーを元に行う
    local shouldConcat(path) = concatPaths == null || std.any([pathMatches(path, concatPath) for concatPath in concatPaths]); // 空配列時は、対象の配列が空のため二つ目の条件がfalseを返す。

    // // nullの扱い指定に従って、上書き時にどちらの値を採用するか決める
    // local keepOrReplace(targetV, patchV) = if !ignoreNull && patchV == null then patchV else targetV;

    // 再帰の葉が終わった後の処理
    local mergeLeaf(path, mergeTarget, mergePatch) = 
        // 方針
        // failOnTypeMismatchフラグがtrueなら、型の比較を行い、不一致の場合errorを返すガード節。ただし、target側がnullなら、比較は不要。（問答無用でpatchを当てればいい。）
        // 両方配列で結合すべき（shouldConcat）なら結合処理を行う。
        // それ以外（両方スカラ値、片方スカラ値、片方オブジェクト型、両方配列（結合指定されていない）、片方配列など）に関しては、ただ上書き（patch側を採用）で良い。（両方オブジェクトや結合すべき配列はここには来ない。）

        if failOnTypeMismatch && mergeTarget != null && std.type(mergeTarget) != std.type(mergePatch) then error 'type mismatch at "' + std.join('.', path) + '", mergeTarget: ' + std.toString(mergeTarget) + ' type is ' + std.type(mergeTarget) + ', mergePatch: ' + std.toString(mergePatch)  + ' type is ' + std.type(mergePatch) + ', fix the patch json file structure to match the target, or remove failOnTypeMismatch( or set it to false) to overwrite with the patch value.'
        else if std.isArray(mergeTarget) && std.isArray(mergePatch) && shouldConcat(path) then mergeTarget + mergePatch
        else mergePatch;


    // 再帰関数定義
    local merge(path, mergeTarget, mergePatch) = 
        if std.isObject(mergeTarget) && std.isObject(mergePatch) then // 両方オブジェクトな時は、まだ葉ではない可能性があるため、再帰呼び出しの可能性がある
            // 両方のオブジェクトのすべての要素（キー）を取得（std.setUnion, std.objectFields）してリストにする。（被りは不要なので消す）（変数にする。`bothObjectsUnionKeys`）
            // オブジェクト内包表記を使い、それぞれに対して、キーごと消すかの判定（この判定はヘルパー関数に切り出す。`shouldExclude(key)`）を行い、消さない場合は値を作成（厳密には付き合わせる相手がなければ終了あれば掘るという処理。この処理もヘルパー関数に切り出す。mergeOrPick(key）する。
            // 判定関数: patch側がnull && (onNullがdelete || (onNullがkeep && targetにそのキーがない))
            // 処理関数: 以下の条件を上から見て処理を行う。
            // patch側にキーがない -> targetの値をそのまま使う
            // targetにキーがない -> patchの値をそのまま使う
            // patch側の値がnull（この時点でonNullはsetしか残らないが、明示的にsetかどうかも確認し、想定外ならerrorで落とす） -> nullで上書き
            // 両方にキーがありpatch側が非null -> まだほれるので再帰呼出（`merge(path + [key], mergeTarget[k], mergePatch[k])`）
            // else -> 想定外パスのためerrorで落とす

            // 両方のオブジェクトのキーのみを和集合する。
            local bothObjectsUnionKeys = std.setUnion(std.objectFields(mergeTarget), std.objectFields(mergePatch));

            // 対象のキーを除外するかどうか。
            local shouldExclude(key) = 
                if !std.objectHas(mergePatch, key) || mergePatch[key] != null then false // 前提として、アクセスできない場合又は対象のキーの値がnullでないならこの話に関係ない
                else if onNull == 'delete' then true // 指示通り問答無用
                else if onNull == 'keep' then !std.objectHas(mergeTarget, key) // 保持すべき対象の値（mergeTarget[key]）があるなら除外してはいけない
                else if onNull == 'set' then false // mergePatch[key]がnullでも関係なく他と同じ挙動
                else error 'unreachable onNull: ' + std.toString(onNull);

            // （それぞれのキーについて、）付き合わせる相手がなければ終了、あれば掘る（mergeを相互再帰）。
            local mergeOrPick(key) = // NOTE: 今回隠しフィールドがないため`key in mergePatch`でも動作する
                if !std.objectHas(mergePatch, key) then mergeTarget[key]
                else if !std.objectHas(mergeTarget, key) then mergePatch[key]
                else if mergePatch[key] == null then (
                    if onNull == 'keep' then mergeTarget[key]
                    else if onNull == 'set' then null
                    else error 'unsupportd onNull: ' + std.toString(onNull)
                )
                else if mergePatch[key] != null then merge(path + [key], mergeTarget[key], mergePatch[key]) // ここまでで、両方キーがあることは確定
                else error 'unreachable, path: ' + std.join('.', path) + ', key: ' + key; 

            { [key]: mergeOrPick(key) for key in bothObjectsUnionKeys if !shouldExclude(key) }

        else mergeLeaf(path, mergeTarget, mergePatch);

    merge([], target, patch);

// 以下の使用は想定はされるものの、現状は不要と判断

// キー名に`.`を含む: エスケープが必要
// パスについて、冒頭から末尾までの一致: 仕組みが必要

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
