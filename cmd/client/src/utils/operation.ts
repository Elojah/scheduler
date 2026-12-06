// Operation is one the scheduler runs, by its key, with an example of its params, the README's.
export type Operation = {
  key: string
  // label says what it does, in a few words.
  label: string
  // help says what its params hold.
  help: string
  // example is params it takes, if it takes any.
  example?: Record<string, unknown>
}

// OperationGroup holds the operations on one kind of device.
export type OperationGroup = {
  label: string
  items: Operation[]
}

// operationGroups are the scheduler's operations, by the kind of device they reach.
export const operationGroups: OperationGroup[] = [
  {
    label: 'None',
    items: [{ key: 'noop', label: 'Does nothing', help: 'Takes no params.' }]
  },
  {
    label: 'SunSpec',
    items: [
      {
        key: 'sunspec_read',
        label: 'Reads points of a model',
        help: 'The device at address, its unit, the model, and the points to read, all of them if none.',
        example: { address: 'sunspec:502', unit: 1, model: 103, points: ['W', 'A', 'PhVphA', 'Hz', 'WH', 'St'] }
      },
      {
        key: 'sunspec_write',
        label: 'Writes points of a model',
        help: "The device at address, its unit, the model, and the points to set: a number, scaled, or an enum's symbol.",
        example: { address: 'sunspec:502', unit: 1, model: 123, points: { WMaxLimPct: 50, WMaxLim_Ena: 'ENABLED' } }
      }
    ]
  },
  {
    label: 'Modbus',
    items: [
      {
        key: 'modbus_read',
        label: 'Reads registers or bits',
        help: 'The device at address, its unit, the table (holding, input, coils or discrete), the first address and how many to read.',
        example: { address: 'sunspec:502', unit: 1, table: 'holding', start: 40000, quantity: 2 }
      },
      {
        key: 'modbus_write',
        label: 'Writes registers or coils',
        help: 'The device at address, its unit, the table (holding or coils), the first address and the values, coils 0 or 1.',
        example: { address: 'plc:502', unit: 1, table: 'holding', start: 0, values: [1, 2] }
      }
    ]
  },
  {
    label: 'MAVLink',
    items: [
      {
        key: 'mavlink_read',
        label: 'Reads parameters',
        help: 'The component at address, over tcp or udp, its system and component IDs, and the parameters to read, all of them if none.',
        example: { address: 'sitl:5760', network: 'tcp', system: 1, component: 1, params: ['BATT_CAPACITY'] }
      },
      {
        key: 'mavlink_write',
        label: 'Writes parameters',
        help: 'The component at address, over tcp or udp, its system and component IDs, and the parameters to set, each of the type it has.',
        example: { address: 'sitl:5760', network: 'tcp', system: 1, component: 1, params: { BATT_CAPACITY: 5200 } }
      }
    ]
  }
]

// findOperation returns the operation keyed key, or undefined for one the scheduler may run that is not listed here.
export const findOperation = (key: string): Operation | undefined => operationGroups.flatMap((g) => g.items).find((o) => o.key === key)

// example returns the params of the operation keyed key's example, as the dialog shows params, or '' for none.
export const example = (key: string): string => {
  const e = findOperation(key)?.example
  return e ? JSON.stringify(e, null, 2) : ''
}
