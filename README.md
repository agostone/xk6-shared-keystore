# xk6-shared-keystore

A k6 extension that provides a shared memory key/value store accessible across all VUs.

## Build

```bash
xk6 build --with github.com/agostone/xk6-shared-keystore
```

## Usage

```javascript
import sharedStore from 'k6/x/sharedkeystore';

export default function () {
  // Set a value
  sharedStore.set('myKey', 'myValue');
  
  // Get a value
  const value = sharedStore.get('myKey');
  console.log(value); // 'myValue'
  
  // Delete a value
  sharedStore.delete('myKey');
  
  // Clear all values
  sharedStore.clear();
}
```

## API

- `set(key, value)` - Store a key/value pair
- `get(key)` - Retrieve a value by key (returns empty string if not found)
- `pop(key)` - Retrieve and remove a key/value pair atomically (returns empty string if not found)
- `delete(key)` - Remove a key/value pair
- `clear()` - Remove all key/value pairs

## Thread Safety

Individual operations (get, set, delete, clear) are thread-safe. However, read-modify-write patterns like incrementing a counter are NOT atomic:

```javascript
// NOT thread-safe - race condition
const counter = sharedStore.get('counter') || '0';
const newCount = parseInt(counter) + 1;
sharedStore.set('counter', newCount.toString());
```

Multiple VUs may read the same value before any writes occur, causing lost updates.
