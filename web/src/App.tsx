import { Routes, Route, Navigate } from 'react-router-dom'
import MainLayout from '@/layouts/MainLayout'
import RequireAuth from '@/components/RequireAuth'
import Login from '@/pages/Login/Login'
import Dashboard from '@/pages/Dashboard/Dashboard'
import UserManagement from '@/pages/UserManagement/UserManagement'
import Profile from '@/pages/Profile/Profile'
import Warehouse from '@/pages/Warehouse/Warehouse'
import Product from '@/pages/Product/Product'
import Order from '@/pages/Order/Order'
import OrderHistory from '@/pages/OrderHistory/OrderHistory'
import Category from '@/pages/Category/Category'
import Inventory from '@/pages/Inventory/Inventory'
import InventoryTransfer from '@/pages/InventoryTransfer/InventoryTransfer'
import Customer from '@/pages/Customer/Customer'
import Supplier from '@/pages/Supplier/Supplier'
import Purchase from '@/pages/Purchase/Purchase'
import Finance from '@/pages/Finance/Finance'
import Stocktake from '@/pages/Stocktake/Stocktake'
import AIChat from '@/pages/AIChat/AIChat'

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route
        element={
          <RequireAuth>
            <MainLayout />
          </RequireAuth>
        }
      >
        <Route index element={<Navigate to="/dashboard" replace />} />
        <Route path="dashboard" element={<Dashboard />} />
        <Route path="users" element={<UserManagement />} />
        <Route path="profile" element={<Profile />} />
        <Route path="warehouses" element={<Warehouse />} />
        <Route path="categories" element={<Category />} />
        <Route path="products" element={<Product />} />
        <Route path="inventories" element={<Inventory />} />
        <Route path="inventory-transfers" element={<InventoryTransfer />} />
        <Route path="orders" element={<Order />} />
        <Route path="order-history" element={<OrderHistory />} />
        <Route path="customers" element={<Customer />} />
        <Route path="suppliers" element={<Supplier />} />
        <Route path="purchases" element={<Purchase />} />
        <Route path="finance" element={<Finance />} />
        <Route path="stocktakes" element={<Stocktake />} />
        <Route path="ai" element={<AIChat />} />
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Route>
    </Routes>
  )
}
