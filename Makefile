build:
	@ go build -o ./bin/ .
run: build
	@ ./bin/mara
test:
	@ go test -v ./...
buildD:
	@ go build -gcflags="all=-N -l" -o ./bin/mara-dbg .
install: build
	@ sudo mv ./bin/mara /usr/local/bin/
