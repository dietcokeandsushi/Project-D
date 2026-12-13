// Shop reviews and the rating that is rebuilt from them.
import { check, finish, login, request } from './client.mjs';

const customer = await login('customer@vehicleassist.local', 'Customer@1234');
const shop = await login('somchai.shop@vehicleassist.local', 'Shop@1234');
const admin = await login('admin@vehicleassist.local', 'Admin@1234');

const mine = await request('GET', '/shops/mine', { token: shop });
const shopId = mine.json.id;
check('shop id', Boolean(shopId), shopId);

async function newRequest(label) {
  const created = await request('POST', '/service-requests', {
    token: customer,
    body: {
      vehicleType: 'car',
      contactPhone: '0812345678',
      province: 'กรุงเทพมหานคร',
      addressLine: 'ถนนพระราม 9',
      issueDescription: label,
    },
  });
  return created.json.id;
}

async function acceptAndFinish(id) {
  const accepted = await request('POST', `/service-requests/${id}/accept`, { token: shop, body: {} });
  check('accept', accepted.status === 200, `status ${accepted.status}`);
  for (const status of ['onTheWay', 'arrived', 'completed']) {
    const moved = await request('PUT', `/service-requests/${id}/status`, { token: shop, body: { status } });
    check(`status -> ${status}`, moved.status === 200, `status ${moved.status}`);
  }
}

// --- 1. review a finished job
const requestId = await newRequest('ทดสอบรีวิว (งานเสร็จ)');
await acceptAndFinish(requestId);

// Count real reviews only: the seed sets a demo rating with no review rows.
const before = await request('GET', `/shops/${shopId}/reviews?pageSize=1`);
const beforeCount = before.json.totalCount ?? 0;

const badRating = await request('POST', `/service-requests/${requestId}/review`, {
  token: customer,
  body: { rating: 6, comment: 'ไม่มีทาง' },
});
check('rating 6 -> 422 rating', badRating.status === 422 && Boolean(badRating.json.errors?.rating), `status ${badRating.status}`);

const created = await request('POST', `/service-requests/${requestId}/review`, {
  token: customer,
  body: { rating: 5, comment: 'ช่างมาตรงเวลา งานเรียบร้อย' },
});
check(
  'create review -> 201 rating 5',
  created.status === 201 && created.json.rating === 5 && created.json.shopId === shopId,
  `status ${created.status} ${JSON.stringify(created.json.errors ?? '')}`,
);
check('review has customer name', Boolean(created.json.customerName), created.json.customerName);

const twice = await request('POST', `/service-requests/${requestId}/review`, { token: customer, body: { rating: 4 } });
check('second review -> 422 requestId', twice.status === 422 && Boolean(twice.json.errors?.requestId), `status ${twice.status}`);

// --- 2. shop rating was refreshed
const after = await request('GET', `/shops/${shopId}`);
check(
  'shop rating count grew by 1',
  (after.json.ratingCount ?? 0) === beforeCount + 1,
  `${beforeCount} -> ${after.json.ratingCount}`,
);
check('shop has a rating average', (after.json.ratingAverage ?? 0) > 0, `${after.json.ratingAverage}`);

// --- 3. list reviews of the shop (public)
const list = await request('GET', `/shops/${shopId}/reviews?pageSize=5`);
check(
  'shop reviews list has the new review',
  list.status === 200 && list.json.items.some((item) => item.id === created.json.id) && list.json.totalCount >= 1,
  `status ${list.status} total ${list.json.totalCount}`,
);

// --- 4. read the review of the request
const read = await request('GET', `/service-requests/${requestId}/review`, { token: customer });
check('customer reads review -> 200', read.status === 200 && read.json.id === created.json.id, `status ${read.status}`);

const shopRead = await request('GET', `/service-requests/${requestId}/review`, { token: shop });
check('assigned shop reads review -> 200', shopRead.status === 200, `status ${shopRead.status}`);

const adminRead = await request('GET', `/service-requests/${requestId}/review`, { token: admin });
check('admin reads review -> 200', adminRead.status === 200, `status ${adminRead.status}`);

// --- 5. a request that is not finished cannot be reviewed
const openId = await newRequest('ทดสอบรีวิว (งานยังไม่เสร็จ)');
const openReview = await request('POST', `/service-requests/${openId}/review`, { token: customer, body: { rating: 5 } });
check(
  'unfinished request -> 422 requestId',
  openReview.status === 422 && Boolean(openReview.json.errors?.requestId),
  `status ${openReview.status}`,
);

const noReview = await request('GET', `/service-requests/${openId}/review`, { token: customer });
check('no review yet -> 404', noReview.status === 404, `status ${noReview.status}`);

// --- 6. only the customer of the request can review
const finishedId = await newRequest('ทดสอบรีวิว (สิทธิ์)');
await acceptAndFinish(finishedId);
const shopReview = await request('POST', `/service-requests/${finishedId}/review`, { token: shop, body: { rating: 5 } });
check('shop cannot review -> 403', shopReview.status === 403, `status ${shopReview.status}`);

// --- 7. a second finished request raises the average correctly
const secondId = await newRequest('ทดสอบรีวิว (ใบที่สอง)');
await acceptAndFinish(secondId);
const second = await request('POST', `/service-requests/${secondId}/review`, { token: customer, body: { rating: 3 } });
check('second review -> 201', second.status === 201, `status ${second.status}`);

const finalShop = await request('GET', `/shops/${shopId}`);
check(
  'average moved toward 3',
  (finalShop.json.ratingAverage ?? 0) < (after.json.ratingAverage ?? 0),
  `${after.json.ratingAverage} -> ${finalShop.json.ratingAverage}`,
);

// --- 8. uploaded comment is trimmed
const trimmed = await request('GET', `/service-requests/${requestId}/review`, { token: customer });
check('comment trimmed', trimmed.json.comment === 'ช่างมาตรงเวลา งานเรียบร้อย', trimmed.json.comment);

finish();
