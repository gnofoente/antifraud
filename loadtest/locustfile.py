import random
import uuid
from datetime import datetime, timezone

from locust import HttpUser, constant_pacing, task

CUSTOMERS = [str(uuid.uuid4()) for _ in range(1000)]
MERCHANTS = [str(uuid.uuid4()) for _ in range(50)]


class PurchaseUser(HttpUser):
    wait_time = constant_pacing(1)

    @task(5)
    def create_purchase(self):
        self.client.post(
            "/purchases",
            json={
                "purchase_id": str(uuid.uuid4()),
                "customer_id": random.choice(CUSTOMERS),
                "merchant_id": random.choice(MERCHANTS),
                "timestamp": datetime.now(timezone.utc).isoformat(),
            },
        )

    @task(1)
    def get_ranking(self):
        self.client.get("/purchases/ranking")
