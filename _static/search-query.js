/* Match the Chinese character pairs added by ChineseManualSearch.split. */
var splitQuery = function (query) {
  return query
    .split(/[^\p{Letter}\p{Number}_\p{Emoji_Presentation}]+/gu)
    .filter(Boolean)
    .flatMap(function (term) {
      return term.split(/([\u3400-\u9fff]+)/u).filter(Boolean).flatMap(function (part) {
        if (!/[\u3400-\u9fff]/u.test(part)) return [part];
        var words = [];
        for (var i = 0; i + 1 < part.length; i++) words.push(part.slice(i, i + 2));
        return words;
      });
    });
};
