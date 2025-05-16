import React, { useState } from 'react';
import { Outlet } from 'react-router-dom';
import Sidebar from './Sidebar';
import Topbar from './Topbar';
import './Layout.css';

const Layout: React.FC = () => {
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);

  const toggleSidebar = () => {
    setSidebarCollapsed(!sidebarCollapsed);
  };

  return (
    <div className={`iam-container ${sidebarCollapsed ? 'iam-sidebar-collapsed' : ''}`}>
      <Sidebar collapsed={sidebarCollapsed} />
      <Topbar toggleSidebar={toggleSidebar} />
      <main className="iam-content">
        <div className="container-fluid py-4">
          <Outlet />
        </div>
      </main>
    </div>
  );
};

export default Layout;