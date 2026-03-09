import sharedStore from 'k6/x/sharedkeystore';
import { sleep } from 'k6';

export const options = {
  vus: 5,
  duration: '10s',
};

export default function () {
  const vuId = __VU;
  const iter = __ITER;
  
  // Each VU writes its own key
  sharedStore.set(`vu-${vuId}`, `iteration-${iter}`);
  
  // Increment a shared counter
  const counter = sharedStore.get('counter') || '0';
  const newCount = parseInt(counter) + 1;
  sharedStore.set('counter', newCount.toString());
  
  // Read data from other VUs
  for (let i = 1; i <= 5; i++) {
    const value = sharedStore.get(`vu-${i}`);
    if (value) {
      console.log(`VU ${vuId} sees VU ${i}: ${value}`);
    }
  }
  
  console.log(`VU ${vuId} - Total counter: ${sharedStore.get('counter')}`);
  
  sleep(1);
}

export function teardown() {
  console.log(`Final counter value: ${sharedStore.get('counter')}`);
  sharedStore.clear();
}
