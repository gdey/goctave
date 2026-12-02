% strings with embedded newlines, tabs-free escapes and quotes
a = "line1\nline2"
b = 'no\nescape'
c = "quote\"inside"
d = 'single''quote'
f = "two\n\nblank"
g = "trailing\n"
h = ["ab\n"; "cd\n"]
k = "a\\b"
m = 'a\\b'
n = "percent %d"
p = "\x41\x42"
q = "\101"
r = "bell-free"
printf("done\n");
