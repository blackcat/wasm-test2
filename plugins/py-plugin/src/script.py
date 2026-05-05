def run(x, y):
    s = add(x, y)
    msg = host_hello()
    char_sum = sum(ord(c) for c in msg)
    return add(s, s) + char_sum
