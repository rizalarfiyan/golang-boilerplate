import sys

statements = covered = 0
for line in open(sys.argv[1]):
    if any(part in line for part in ("/modules/user/domain/", "/modules/user/usecase/", "/modules/auth/domain/", "/modules/auth/usecase/")):
        location, count, hits = line.split()
        statements += int(count)
        if int(hits):
            covered += int(count)
percent = 100 * covered / statements if statements else 0
print(f"Business coverage {percent:.1f}%")
raise SystemExit(0 if percent >= 80 else 1)
