FROM redis:8-alpine

EXPOSE 6379

HEALTHCHECK --interval=10s --timeout=3s --start-period=20s --start-interval=1s \
  CMD redis-cli ping | grep -q PONG

# Write changes to disk every second so links survive a restart.
CMD ["redis-server", "--appendonly", "yes"]
