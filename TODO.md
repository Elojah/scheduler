# TODO

## Short-term

- [x] Real operations in place of `noop`, reading `Options.Params`: `sunspec_read`.
- [ ] An operation checks its params at Create and Update, refusing them as `invalid`: today the operations' are only
  decoded at each time, failing it with a warn. `schedule.ParamsError`, and a write's checks before any request, are
  what to map.
- [ ] A bare RRULE, without DTSTART, starting from now: store the set with the DTSTART added, so that it reads back
  the same.

- [ ] `mavlink`'s go.mod requirement at its first tag, rather than a pseudo-version.
- [ ] `mavlink_write` encoding integers bytewise for PX4 (`MAV_PROTOCOL_CAPABILITY_PARAM_ENCODE_BYTEWISE`), as
  `../mavlink`'s `param.Param` documents: values are now cast, as ArduPilot reads them.
- [ ] `modbus_read` and `modbus_write` over RTU over TCP, for serial-to-Ethernet gateways: a `transport` param,
  `modbus.NewRTUTransport` on the connection.

## Mid-term

- [ ] multicast between alarms and operations: `fn` only publishes a firing, non-blocking, to a `multicast.Group`, each
  operation being a subscriber filtered on its key, with its own buffer, timeout and retry, so that an alarm stays on
  time whatever its operation costs. One more subscriber publishes each firing to `<prefix>/schedules/<id>/fired`.
- [ ] Each schedule's state retained on `<prefix>/schedules/<id>`, so that a client subscribing gets them all.
- [ ] Broker credentials and TLS from `mqtt.Config` (`autopaho.ClientConfig.ConnectUsername`, `TlsCfg`).
- [ ] A simulated MAVLink vehicle in `docker-compose.yml`, once `../mavlink` has a command serving `vehicle` (its
  TODO plans `mavlinkd`), as the `sunspec` service serves an inverter.
