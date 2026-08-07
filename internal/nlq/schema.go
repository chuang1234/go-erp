package nlq

// SchemaDescription 返回给大模型的中文数据 schema 说明（用于理解业务语义与字段含义）。
// 注意：这是静态摘要，若数据库结构变更需同步更新。各表的 tenant_id 字段用于多租户隔离，
// 所有查询都由系统在 SQL 中强制注入当前租户的 tenant_id，模型无需处理。
const SchemaDescription = `数据库（MySQL）主要表与字段说明（均已按租户隔离）：

- tenants（租户/公司）: id, name(公司名), code(租户编码), status(1正常0停用)
- users（用户/员工）: id, tenant_id, username, name, email, phone, role(admin/manager/staff), status(1启用0禁用)
- customers（客户）: id, tenant_id, name, code, contact, phone, region(销售区域), status
- suppliers（供应商）: id, tenant_id, name, code, contact, phone, status
- warehouses（仓库）: id, tenant_id, name, code, sales_regions(逗号分隔销售区域, 空=不限), status
- categories（商品目录/分类，多级父子结构）: id, tenant_id, name(分类名称，可能是中文如"书籍"也可能是英文如"Books"), parent_id(父目录ID，0=一级/无父级), status。分类是多级父子关系：商品通常挂在【最末级（叶子）分类】上，其 parent_id 指向上级分类，上级还可能继续有父级，层层向上。因此按"某类商品"筛选时，不仅要匹配商品所属分类本身，还要向上追溯其父级、祖父级……任一祖先分类的 name 命中即可（MySQL 5.7 不支持递归 CTE，需用 LEFT JOIN 逐级自连向上查询，见示例）。
- products（商品 SPU：同款商品聚合，承载名称/分类/品牌/单位等共性）: id, tenant_id, name(商品名), category_id(关联目录), brand(品牌), unit(单位,枚举code如 PIECE/BOX/KG/SET/PAIR), image(主图URL), description, status(draft/on_sale/off_shelf)。单价/条码/安全库存/规格等随变体不同的字段在 product_skus（SKU）表，不在本表。
  * 商品采用【SPU + SKU 两级模型】：products 是 SPU（同款聚合），product_skus 是 SKU（具体可卖单元，含货号/价格/货币/安全库存/规格）。询问"有多少商品"统计 products 表；询问"有多少 SKU"、"SKU 数量"统计 product_skus 表。
  * 按"某类商品 / 某类目 / 某分类"筛选时，是筛选【商品所属分类 categories】，不是按商品名称 name 匹配：用 products.category_id = categories.id 关联 categories 表，再用 categories.name 过滤。分类名称可能是中文（如 书籍）也可能是英文（如 Books）。
- product_skus（商品 SKU：具体可卖单元，库存/价格/条码均挂在此表）: id, tenant_id, product_id(所属SPU), product_name(商品名快照), sku_code(货号/编码,租户内唯一), spec_snapshot(规格组合JSON冗余,如 [{"name":"颜色","value":"黑"}]), price(decimal销售价), cost_price(decimal成本价), currency(价格货币单位枚举code,如 CNY/USD/EUR/HKD/JPY/GBP,默认 CNY), warning_threshold(安全库存阈值,<=0不预警), barcode(条码), status(draft/on_sale/off_shelf)
  * unit 与 currency 均为枚举 code（如 PIECE / CNY），不是中文，统计时直接按 code 分组/筛选即可
- product_warehouses（商品-仓库关联）: product_id, warehouse_id
- inventories（库存，按仓库+SKU）: warehouse_id, sku_id(SKU ID), product_id(冗余:所属SPU,便于按商品聚合), quantity(可用库存), locked_quantity(锁定在途库存)
- inventory_histories（库存变动流水）: warehouse_id, product_id(冗余:所属SPU), sku_id(SKU ID), change_type(库存变动类型: stock_in/stock_out/adjust/transfer/reserve/release/return), change_qty(变动量,正增负减), before_qty, after_qty, ref_type(关联单据:order/manual/adjust/purchase/transfer), ref_id, operator_id, created_at
  * change_type 取值: stock_in(入库) / stock_out(出库) / adjust(调整) / transfer(调拨) / reserve(预留) / release(释放预留) / return(退货回补)
- inventory_transfers（库存调拨单: 一次跨仓库调拨一条业务记录，便于查询调拨历史与追溯）: id, tenant_id, from_warehouse_id(源仓库ID), to_warehouse_id(目标仓库ID), product_id, quantity(调拨数量), remark(备注), operator_id(操作人ID), operator_name(操作人姓名快照), created_at(调拨时间)
  * 与 inventory_histories 互补：流水按可用库存变动记（一次调拨产生转出/转入两笔，change_type='transfer'），本表是一条业务维度的调拨记录（源仓→目标仓、商品、数量、备注、操作人）。用户问"调拨记录 / 调拨历史 / 谁在什么时候把什么从A仓调到B仓"时，优先查本表，可按 from_warehouse_id / to_warehouse_id / product_id 过滤，关联 warehouses 取仓库名、products 取商品名、users 取操作人。
- orders（订单主表）: order_no, warehouse_id, region, customer_id, customer_name(快照), status, total_amount(金额), created_at
  * status 取值: pending(待确认) / paid(已确认) / shipped(已发货) / completed(已完成) / cancelled(已取消) / returned(已退货)
  * 统计销售额时通常只计 paid/shipped/completed
- order_items（订单明细）: order_id, product_id(所属SPU), sku_id(SKU ID), sku_code(SKU编码快照), specs(规格组合快照JSON), product_name(SPU名快照), quantity, unit_price(快照单价), amount
- purchase_orders（采购单主表）: order_no, supplier_id, supplier_name(快照), warehouse_id, status, total_amount, created_at
  * status 取值: pending(待入库) / completed(已入库) / cancelled(已取消)
- purchase_order_items（采购单明细）: purchase_order_id, product_id(所属SPU), sku_id(SKU ID), sku_code(SKU编码快照), specs(规格组合快照JSON), product_name(SPU名快照), quantity, unit_price(采购单价), amount
- order_histories（订单修改历史/审计流水）: order_id, order_no(订单号快照), op_type(操作类型), op_by(操作人ID), op_by_name(操作人名称快照), before(变更前JSON快照), after(变更后JSON快照), changes(变更明细JSON), remark(备注/原因), created_at
  * op_type 取值: create(创建订单) / status_change(状态变更) / cancel(取消订单) / delete(删除订单) / update_remark(修改备注)
  * before/after/changes 为 JSON 文本列，通常无需 SELECT；只有需要查看明细时才选取。提取其中成员【不要用 ->> / -> 运算符（MySQL 5.7 不支持）】，改用 JSON_UNQUOTE(JSON_EXTRACT(NULLIF(col,''),'$.path'))（务必用 NULLIF 包裹，空串/空值会触发 "Invalid JSON text" 错误，NULLIF 可安全转为 NULL）

金额字段为 decimal；时间字段为 created_at 等 datetime。
所有查询都已由系统自动限定当前租户（tenant_id = 当前登录租户），不会跨租户。`

// schemaNote 简短提示，嵌入到路由/汇总 prompt。
const schemaNote = "附：数据库主要表含 tenants/users/customers/suppliers/warehouses/categories/products/product_skus/inventories/inventory_histories/inventory_transfers/orders/order_items/purchase_orders/purchase_order_items/order_histories；所有数据按 tenant_id 隔离。商品采用 SPU（products，含名称/分类/品牌/单位等共性）+ SKU（product_skus，含货号 sku_code、价格 price、货币 currency、安全库存 warning_threshold）两级模型，库存 inventories 按（仓库+sku）记录，金额用 decimal（product_skus.price 配 currency 货币单位），订单状态含 paid/shipped/completed 等。"
