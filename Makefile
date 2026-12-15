test:
	go test ./...

bench:
	go test -bench=. -benchmem -count=1 -run=^$$ .

clean:
	rm -f render_*.png
