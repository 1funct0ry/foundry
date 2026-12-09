package kvstore

// TODO: Parse command lines and format replies. Command names are not case-
// sensitive. For SET the value is the rest of the line. Quote strings with
// strconv.Quote. Replies: OK, (nil), (integer) N, arrays as "1) ...", and
// ERR <message>.
