import uuid
from datetime import datetime
from sqlalchemy import Column, String, Boolean, DateTime, Text, Float, Integer, ForeignKey, JSON
from sqlalchemy.orm import relationship
from app.core.database import Base


def generate_uuid():
    return str(uuid.uuid4())


class TimestampMixin:
    created_at = Column(DateTime, default=datetime.utcnow)
    updated_at = Column(DateTime, default=datetime.utcnow, onupdate=datetime.utcnow)
    created_by = Column(String(36), nullable=True)
    updated_by = Column(String(36), nullable=True)
    deleted_at = Column(DateTime, nullable=True)


class Organization(Base, TimestampMixin):
    __tablename__ = "organizations"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False)
    org_type = Column(String(50), default="company")
    contact_person = Column(String(100))
    contact_phone = Column(String(20))
    contact_email = Column(String(100))
    address = Column(Text)
    is_active = Column(Boolean, default=True)
    parent_id = Column(String(36), ForeignKey("organizations.id"), nullable=True)


class User(Base, TimestampMixin):
    __tablename__ = "users"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    username = Column(String(50), unique=True, nullable=False, index=True)
    email = Column(String(100), unique=True, nullable=False)
    phone = Column(String(20))
    hashed_password = Column(String(255), nullable=False)
    real_name = Column(String(50))
    avatar = Column(String(500))
    org_id = Column(String(36), ForeignKey("organizations.id"), nullable=True)
    role_id = Column(String(36), ForeignKey("roles.id"), nullable=True)
    is_active = Column(Boolean, default=True)
    is_superuser = Column(Boolean, default=False)
    last_login_at = Column(DateTime, nullable=True)
    last_login_ip = Column(String(50))

    role = relationship("Role", foreign_keys=[role_id])


class Role(Base, TimestampMixin):
    __tablename__ = "roles"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(50), unique=True, nullable=False)
    code = Column(String(50), unique=True, nullable=False)
    description = Column(String(200))
    is_active = Column(Boolean, default=True)
    permissions = Column(JSON, default=list)


class Customer(Base, TimestampMixin):
    __tablename__ = "customers"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False, index=True)
    customer_type = Column(String(50), default="enterprise")
    industry = Column(String(100))
    contact_person = Column(String(100))
    contact_phone = Column(String(20))
    contact_email = Column(String(100))
    address = Column(Text)
    credit_rating = Column(String(20), default="A")
    status = Column(String(20), default="active")
    remark = Column(Text)


class Supplier(Base, TimestampMixin):
    __tablename__ = "suppliers"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False, index=True)
    supplier_type = Column(String(50), default="material")
    contact_person = Column(String(100))
    contact_phone = Column(String(20))
    contact_email = Column(String(100))
    address = Column(Text)
    qualification_level = Column(String(20), default="A")
    status = Column(String(20), default="active")
    remark = Column(Text)


class Material(Base, TimestampMixin):
    __tablename__ = "materials"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False, index=True)
    material_type = Column(String(50), default="raw")
    category = Column(String(100))
    specification = Column(String(200))
    unit = Column(String(20), default="个")
    unit_price = Column(Float, default=0)
    safety_stock = Column(Float, default=0)
    status = Column(String(20), default="active")
    remark = Column(Text)
    manufacturer_params = Column(JSON, default=dict)


class Project(Base, TimestampMixin):
    __tablename__ = "projects"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False, index=True)
    project_type = Column(String(50), default="power_surveillance")
    customer_id = Column(String(36), ForeignKey("customers.id"))
    status = Column(String(20), default="planning")
    priority = Column(String(20), default="medium")
    start_date = Column(DateTime)
    end_date = Column(DateTime)
    budget = Column(Float, default=0)
    description = Column(Text)
    remark = Column(Text)
    parent_project_id = Column(String(36), ForeignKey("projects.id"), nullable=True)
    manager_id = Column(String(36), ForeignKey("users.id"))
    location = Column(String(200))

    batches = relationship("GoodsBatch", foreign_keys="GoodsBatch.project_id", back_populates="project", cascade="all, delete-orphan")


class GoodsBatch(Base, TimestampMixin):
    __tablename__ = "goods_batches"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    lot_no = Column(String(50), unique=True, nullable=False, index=True)
    project_id = Column(String(36), ForeignKey("projects.id"))
    product_id = Column(String(36), ForeignKey("products.id"))
    quantity = Column(Integer, default=1)
    status = Column(String(20), default="pending")
    production_date = Column(DateTime)
    expiry_date = Column(DateTime)
    remark = Column(Text)

    project = relationship("Project", foreign_keys=[project_id], back_populates="batches")


class Product(Base, TimestampMixin):
    __tablename__ = "products"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False, index=True)
    product_type = Column(String(50))
    specification = Column(String(200))
    model = Column(String(100))
    unit = Column(String(20), default="台")
    unit_price = Column(Float, default=0)
    status = Column(String(20), default="active")
    remark = Column(Text)


class BOM(Base, TimestampMixin):
    __tablename__ = "boms"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    bom_no = Column(String(50), unique=True, nullable=False, index=True)
    name = Column(String(200), nullable=False)
    bom_type = Column(String(50), default="product")
    project_id = Column(String(36), ForeignKey("projects.id"), nullable=True)
    batch_id = Column(String(36), ForeignKey("goods_batches.id"), nullable=True)
    product_id = Column(String(36), ForeignKey("products.id"), nullable=True)
    parent_bom_id = Column(String(36), ForeignKey("boms.id"), nullable=True)
    version = Column(String(20), default="1.0")
    status = Column(String(20), default="draft")
    description = Column(Text)
    remark = Column(Text)
    level = Column(Integer, default=0)
    is_primary = Column(Boolean, default=False)

    items = relationship("BOMItem", foreign_keys="BOMItem.bom_id", back_populates="bom", cascade="all, delete-orphan")


class BOMItem(Base, TimestampMixin):
    __tablename__ = "bom_items"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    bom_id = Column(String(36), ForeignKey("boms.id"), nullable=False)
    parent_item_id = Column(String(36), ForeignKey("bom_items.id"), nullable=True)
    material_id = Column(String(36), ForeignKey("materials.id"))
    child_bom_id = Column(String(36), ForeignKey("boms.id"), nullable=True)
    item_code = Column(String(50))
    item_name = Column(String(200), nullable=False)
    item_type = Column(String(50), default="component")
    quantity = Column(Float, default=1)
    unit = Column(String(20), default="个")
    position_x = Column(Float, default=0)
    position_y = Column(Float, default=0)
    position_z = Column(Float, default=0)
    rotation_x = Column(Float, default=0)
    rotation_y = Column(Float, default=0)
    rotation_z = Column(Float, default=0)
    scale_x = Column(Float, default=1)
    scale_y = Column(Float, default=1)
    scale_z = Column(Float, default=1)
    sort_order = Column(Integer, default=0)
    remark = Column(Text)
    manufacturing_params = Column(JSON, default=dict)

    bom = relationship("BOM", foreign_keys=[bom_id], back_populates="items")


class PurchaseOrder(Base, TimestampMixin):
    __tablename__ = "purchase_orders"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    order_no = Column(String(50), unique=True, nullable=False, index=True)
    supplier_id = Column(String(36), ForeignKey("suppliers.id"))
    project_id = Column(String(36), ForeignKey("projects.id"), nullable=True)
    status = Column(String(20), default="draft")
    total_amount = Column(Float, default=0)
    order_date = Column(DateTime)
    expected_date = Column(DateTime)
    remark = Column(Text)


class PurchaseOrderItem(Base, TimestampMixin):
    __tablename__ = "purchase_order_items"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    order_id = Column(String(36), ForeignKey("purchase_orders.id"), nullable=False)
    material_id = Column(String(36), ForeignKey("materials.id"))
    quantity = Column(Float, default=1)
    unit_price = Column(Float, default=0)
    amount = Column(Float, default=0)
    received_quantity = Column(Float, default=0)
    remark = Column(Text)


class ProductionOrder(Base, TimestampMixin):
    __tablename__ = "production_orders"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    order_no = Column(String(50), unique=True, nullable=False, index=True)
    project_id = Column(String(36), ForeignKey("projects.id"))
    product_id = Column(String(36), ForeignKey("products.id"))
    bom_id = Column(String(36), ForeignKey("boms.id"), nullable=True)
    batch_id = Column(String(36), ForeignKey("goods_batches.id"), nullable=True)
    quantity = Column(Integer, default=1)
    status = Column(String(20), default="pending")
    priority = Column(String(20), default="normal")
    planned_start = Column(DateTime)
    planned_end = Column(DateTime)
    actual_start = Column(DateTime)
    actual_end = Column(DateTime)
    line_id = Column(String(36), nullable=True)
    remark = Column(Text)


class Warehouse(Base, TimestampMixin):
    __tablename__ = "warehouses"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    code = Column(String(50), unique=True, nullable=False, index=True)
    warehouse_type = Column(String(50), default="raw_material")
    location = Column(String(200))
    manager_id = Column(String(36), ForeignKey("users.id"))
    status = Column(String(20), default="active")
    remark = Column(Text)


class Inventory(Base, TimestampMixin):
    __tablename__ = "inventory"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    warehouse_id = Column(String(36), ForeignKey("warehouses.id"), nullable=False)
    material_id = Column(String(36), ForeignKey("materials.id"), nullable=False)
    batch_id = Column(String(36), ForeignKey("goods_batches.id"), nullable=True)
    quantity = Column(Float, default=0)
    reserved_quantity = Column(Float, default=0)
    available_quantity = Column(Float, default=0)
    unit = Column(String(20), default="个")
    location_code = Column(String(50))
    status = Column(String(20), default="normal")


class Contract(Base, TimestampMixin):
    __tablename__ = "contracts"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    contract_no = Column(String(50), unique=True, nullable=False, index=True)
    title = Column(String(300), nullable=False)
    contract_type = Column(String(50), default="sales")
    customer_id = Column(String(36), ForeignKey("customers.id"), nullable=True)
    supplier_id = Column(String(36), ForeignKey("suppliers.id"), nullable=True)
    project_id = Column(String(36), ForeignKey("projects.id"), nullable=True)
    amount = Column(Float, default=0)
    sign_date = Column(DateTime)
    start_date = Column(DateTime)
    end_date = Column(DateTime)
    status = Column(String(20), default="draft")
    party_a_name = Column(String(200))
    party_b_name = Column(String(200))
    content = Column(Text)
    remark = Column(Text)


class AuditLog(Base):
    __tablename__ = "audit_logs"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    action = Column(String(50), nullable=False, index=True)
    resource_type = Column(String(50), nullable=False)
    resource_id = Column(String(36))
    user_id = Column(String(36), ForeignKey("users.id"))
    username = Column(String(50))
    before_data = Column(JSON)
    after_data = Column(JSON)
    ip_address = Column(String(50))
    user_agent = Column(String(500))
    created_at = Column(DateTime, default=datetime.utcnow)
    details = Column(Text)


class ModelAsset(Base, TimestampMixin):
    __tablename__ = "model_assets"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    name = Column(String(200), nullable=False)
    filename = Column(String(255))
    format = Column(String(20), default="glb")
    file_url = Column(String(500))
    file_size = Column(Integer, default=0)
    category = Column(String(100), default="component")
    vendor = Column(String(200))
    version = Column(String(50), default="1.0")
    is_procedural = Column(Boolean, default=False)
    param_defs = Column(JSON, default=list)
    thumbnail_url = Column(String(500))
    status = Column(String(20), default="active")
    uploader_id = Column(String(36), ForeignKey("users.id"))
    description = Column(Text)


class SystemSetting(Base):
    __tablename__ = "system_settings"

    id = Column(String(36), primary_key=True, default=generate_uuid)
    setting_key = Column(String(100), unique=True, nullable=False)
    setting_value = Column(Text)
    value_type = Column(String(20), default="string")
    category = Column(String(50), default="general")
    description = Column(String(500))
    updated_at = Column(DateTime, default=datetime.utcnow, onupdate=datetime.utcnow)
