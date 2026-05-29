# BSD make forwards to GNUmakefile when gmake is available.
.PHONY: all
all:
	@gmake -f GNUmakefile $@ 2>/dev/null || $(MAKE) -f GNUmakefile $@

%:
	@gmake -f GNUmakefile $@ 2>/dev/null || $(MAKE) -f GNUmakefile $@
