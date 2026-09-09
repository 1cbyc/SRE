"""Create service metadata table."""

import sqlalchemy as sa
from alembic import op

revision: str = "20260909_01"
down_revision: str | None = None
branch_labels: str | None = None
depends_on: str | None = None


def upgrade() -> None:
    op.create_table(
        "service_meta",
        sa.Column("key", sa.String(length=64), primary_key=True),
        sa.Column("value", sa.String(length=255), nullable=False),
        sa.CheckConstraint("length(key) > 0", name="ck_service_meta_key_not_empty"),
    )


def downgrade() -> None:
    op.drop_table("service_meta")
