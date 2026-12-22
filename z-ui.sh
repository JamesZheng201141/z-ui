#!/bin/bash

red='\033[0;31m'
green='\033[0;32m'
yellow='\033[0;33m'
plain='\033[0m'

# check root
[[ $EUID -ne 0 ]] && echo -e "${red}错误: ${plain} 必须使用root用户运行此脚本！\n" && exit 1

# check os
if [[ -f /etc/redhat-release ]]; then
    release="centos"
elif cat /etc/issue | grep -Eqi "debian"; then
    release="debian"
elif cat /etc/issue | grep -Eqi "ubuntu"; then
    release="ubuntu"
elif cat /etc/issue | grep -Eqi "centos|red hat|redhat"; then
    release="centos"
elif cat /proc/version | grep -Eqi "debian"; then
    release="debian"
elif cat /proc/version | grep -Eqi "ubuntu"; then
    release="ubuntu"
elif cat /proc/version | grep -Eqi "centos|red hat|redhat"; then
    release="centos"
else
    echo -e "${red}未检测到系统版本，请联系脚本作者！${plain}\n" && exit 1
fi

os_version=""

# os version
if [[ -f /etc/os-release ]]; then
    os_version=$(awk -F'[= ."]' '/VERSION_ID/{print $3}' /etc/os-release)
fi
if [[ -z "$os_version" && -f /etc/lsb-release ]]; then
    os_version=$(awk -F'[= ."]+' '/DISTRIB_RELEASE/{print $2}' /etc/lsb-release)
fi

if [[ x"${release}" == x"centos" ]]; then
    if [[ ${os_version} -le 6 ]]; then
        echo -e "${red}请使用 CentOS 7 或更高版本的系统！${plain}\n" && exit 1
    fi
elif [[ x"${release}" == x"ubuntu" ]]; then
    if [[ ${os_version} -lt 16 ]]; then
        echo -e "${red}请使用 Ubuntu 16 或更高版本的系统！${plain}\n" && exit 1
    fi
elif [[ x"${release}" == x"debian" ]]; then
    if [[ ${os_version} -lt 8 ]]; then
        echo -e "${red}请使用 Debian 8 或更高版本的系统！${plain}\n" && exit 1
    fi
fi

confirm() {
    if [[ $# > 1 ]]; then
        echo && read -p "$1 [默认$2]: " temp
        if [[ x"${temp}" == x"" ]]; then
            temp=$2
        fi
    else
        read -p "$1 [y/n]: " temp
    fi
    if [[ x"${temp}" == x"y" || x"${temp}" == x"Y" ]]; then
        return 0
    else
        return 1
    fi
}

confirm_restart() {
    confirm "是否重启面板，重启面板也会重启 xray" "y"
    if [[ $? == 0 ]]; then
        restart
    else
        show_menu
    fi
}

before_show_menu() {
    echo && echo -n -e "${yellow}按回车返回主菜单: ${plain}" && read temp
    show_menu
}

install() {
    bash <(curl -Ls https://raw.githubusercontent.com/JamesZheng201141/z-ui/main/install.sh)
    if [[ $? == 0 ]]; then
        if [[ $# == 0 ]]; then
            start
        else
            start 0
        fi
    fi
}

update() {
    confirm "本功能会从 GitHub 更新 z-ui 面板，不会修改 X-ray 版本，是否继续?" "n"
    if [[ $? != 0 ]]; then
        echo -e "${red}已取消${plain}"
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 0
    fi

    local arch
    case "$(uname -m)" in
        x86_64|amd64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *)
            echo -e "${red}不支持的架构: $(uname -m)${plain}"
            return 1
            ;;
    esac

    local latest_version
    latest_version=$(curl -fsSL "https://api.github.com/repos/JamesZheng201141/z-ui/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' | head -1)
    if [[ -z "${latest_version}" ]]; then
        echo -e "${red}无法从 GitHub 获取 z-ui 最新版本${plain}"
        return 1
    fi

    local temp_dir
    temp_dir=$(mktemp -d)
    if ! wget -q --show-progress -O "${temp_dir}/z-ui.tar.gz" "https://github.com/JamesZheng201141/z-ui/releases/download/${latest_version}/z-ui-linux-${arch}.tar.gz"; then
        echo -e "${red}下载 z-ui ${latest_version} 失败${plain}"
        rm -rf "${temp_dir}"
        return 1
    fi
    if ! tar -xzf "${temp_dir}/z-ui.tar.gz" -C "${temp_dir}" z-ui/z-ui z-ui/z-ui.sh z-ui/z-ui.service; then
        echo -e "${red}解压 z-ui ${latest_version} 失败${plain}"
        rm -rf "${temp_dir}"
        return 1
    fi

    systemctl stop z-ui
    sleep 1
    if ! install -m 755 "${temp_dir}/z-ui/z-ui" /usr/local/z-ui/z-ui ||
        ! install -m 755 "${temp_dir}/z-ui/z-ui.sh" /usr/local/z-ui/z-ui.sh ||
        ! install -m 755 "${temp_dir}/z-ui/z-ui.sh" /usr/bin/z-ui ||
        ! install -m 644 "${temp_dir}/z-ui/z-ui.service" /etc/systemd/system/z-ui.service; then
        echo -e "${red}替换 z-ui 文件失败，正在恢复启动旧版本${plain}"
        rm -rf "${temp_dir}"
        systemctl start z-ui
        return 1
    fi
    rm -rf "${temp_dir}"

    systemctl daemon-reload
    systemctl enable z-ui >/dev/null 2>&1
    systemctl start z-ui
    sleep 2
    check_status
    if [[ $? == 0 ]]; then
        echo -e "${green}z-ui ${latest_version} 更新成功，X-ray 版本未改变${plain}"
    else
        echo -e "${red}z-ui 文件已更新，但服务启动失败，请检查日志${plain}"
    fi
    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

set_xray_version() {
    local arch
    case "$(uname -m)" in
        x86_64|amd64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *)
            echo -e "${red}不支持的架构: $(uname -m)${plain}"
            return 1
            ;;
    esac

    local xray_binary="/usr/local/z-ui/bin/xray-linux-${arch}"
    echo ""
    echo -e "当前 X-ray: ${green}$("${xray_binary}" -version 2>/dev/null | head -1)${plain}"
    echo "正在从 XTLS/Xray-core GitHub Releases 获取版本列表..."

    local releases=()
    local tag
    while IFS= read -r tag; do
        releases+=("${tag}")
    done < <(curl -fsSL "https://api.github.com/repos/XTLS/Xray-core/releases" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

    if [[ ${#releases[@]} == 0 ]]; then
        echo -e "${red}无法从 GitHub 获取 X-ray 版本列表${plain}"
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 1
    fi

    local count=${#releases[@]}
    if [[ ${count} -gt 15 ]]; then
        count=15
    fi
    for ((i = 0; i < count; i++)); do
        echo -e "  ${green}$((i + 1)).${plain} ${releases[i]}"
    done

    local selection version
    read -r -p "请选择版本序号，或直接输入版本号 [0 取消]: " selection
    if [[ -z "${selection}" || "${selection}" == "0" ]]; then
        if [[ $# == 0 ]]; then
            show_menu
        fi
        return 0
    fi
    if [[ "${selection}" =~ ^[0-9]+$ ]]; then
        if [[ ${selection} -lt 1 || ${selection} -gt ${count} ]]; then
            echo -e "${red}版本序号超出范围${plain}"
            if [[ $# == 0 ]]; then
                before_show_menu
            fi
            return 1
        fi
        version="${releases[$((selection - 1))]}"
    else
        version="${selection}"
        if [[ "${version}" != v* ]]; then
            version="v${version}"
        fi
    fi

    if [[ ! "${version}" =~ ^v[0-9A-Za-z._-]+$ ]]; then
        echo -e "${red}无效的 X-ray 版本号: ${version}${plain}"
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 1
    fi

    confirm "确定将 X-ray 切换至 ${version} 吗？更新期间面板会短暂停止" "n"
    if [[ $? != 0 ]]; then
        echo -e "${yellow}已取消${plain}"
        if [[ $# == 0 ]]; then
            show_menu
        fi
        return 0
    fi

    systemctl stop z-ui
    sleep 1
    if ! (cd /usr/local/z-ui && ./z-ui xray-install --version "${version}"); then
        echo -e "${red}X-ray ${version} 安装失败，正在恢复启动原版本${plain}"
        systemctl start z-ui
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 1
    fi

    systemctl start z-ui
    sleep 2
    check_status
    if [[ $? == 0 ]]; then
        echo -e "${green}X-ray ${version} 安装成功，z-ui 已恢复运行${plain}"
        echo -e "当前 X-ray: ${green}$("${xray_binary}" -version 2>/dev/null | head -1)${plain}"
    else
        echo -e "${red}X-ray 已更新，但 z-ui 启动失败，请检查日志${plain}"
    fi
    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

uninstall() {
    confirm "确定要卸载面板吗，xray 也会卸载?" "n"
    if [[ $? != 0 ]]; then
        if [[ $# == 0 ]]; then
            show_menu
        fi
        return 0
    fi
    systemctl stop z-ui
    systemctl disable z-ui
    rm /etc/systemd/system/z-ui.service -f
    systemctl daemon-reload
    systemctl reset-failed
    rm /etc/z-ui/ -rf
    rm /usr/local/z-ui/ -rf

    echo ""
    echo -e "卸载成功，如果你想删除此脚本，则退出脚本后运行 ${green}rm /usr/bin/z-ui -f${plain} 进行删除"
    echo ""

    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

reset_user() {
    local new_username new_password confirm_password

    while [[ -z "${new_username}" ]]; do
        read -r -p "请输入新用户名: " new_username
        new_username="${new_username#"${new_username%%[![:space:]]*}"}"
        new_username="${new_username%"${new_username##*[![:space:]]}"}"
        if [[ -z "${new_username}" ]]; then
            echo -e "${red}用户名不能为空${plain}"
        fi
    done

    while true; do
        read -r -s -p "请输入新密码（输入不会回显）: " new_password
        echo ""
        if [[ -z "${new_password}" ]]; then
            echo -e "${red}密码不能为空${plain}"
            continue
        fi
        read -r -s -p "请再次输入新密码: " confirm_password
        echo ""
        if [[ "${new_password}" == "${confirm_password}" ]]; then
            break
        fi
        echo -e "${red}两次输入的密码不一致，请重新输入${plain}"
    done

    if ! /usr/local/z-ui/z-ui setting -username "${new_username}" -password "${new_password}"; then
        echo -e "${red}修改用户名和密码失败${plain}"
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 1
    fi

    echo -e "用户名已修改为 ${green}${new_username}${plain}，密码已更新"
    confirm_restart
}

reset_config() {
    confirm "确定要重置所有面板设置吗，账号数据不会丢失，用户名和密码不会改变" "n"
    if [[ $? != 0 ]]; then
        if [[ $# == 0 ]]; then
            show_menu
        fi
        return 0
    fi
    /usr/local/z-ui/z-ui setting -reset
    echo -e "所有面板设置已重置为默认值，现在请重启面板，并使用默认的 ${green}54321${plain} 端口访问面板"
    confirm_restart
}

set_port() {
    echo && echo -n -e "输入端口号[1-65535]: " && read port
    if [[ -z "${port}" ]]; then
        echo -e "${yellow}已取消${plain}"
        before_show_menu
    else
        /usr/local/z-ui/z-ui setting -port ${port}
        echo -e "设置端口完毕，现在请重启面板，并使用新设置的端口 ${green}${port}${plain} 访问面板"
        confirm_restart
    fi
}

start() {
    check_status
    if [[ $? == 0 ]]; then
        echo ""
        echo -e "${green}面板已运行，无需再次启动，如需重启请选择重启${plain}"
    else
        systemctl start z-ui
        sleep 2
        check_status
        if [[ $? == 0 ]]; then
            echo -e "${green}z-ui 启动成功${plain}"
        else
            echo -e "${red}面板启动失败，可能是因为启动时间超过了两秒，请稍后查看日志信息${plain}"
        fi
    fi

    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

stop() {
    check_status
    if [[ $? == 1 ]]; then
        echo ""
        echo -e "${green}面板已停止，无需再次停止${plain}"
    else
        systemctl stop z-ui
        sleep 2
        check_status
        if [[ $? == 1 ]]; then
            echo -e "${green}z-ui 与 xray 停止成功${plain}"
        else
            echo -e "${red}面板停止失败，可能是因为停止时间超过了两秒，请稍后查看日志信息${plain}"
        fi
    fi

    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

restart() {
    systemctl restart z-ui
    sleep 2
    check_status
    if [[ $? == 0 ]]; then
        echo -e "${green}z-ui 与 xray 重启成功${plain}"
    else
        echo -e "${red}面板重启失败，可能是因为启动时间超过了两秒，请稍后查看日志信息${plain}"
    fi
    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

status() {
    systemctl status z-ui -l
    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

enable() {
    systemctl enable z-ui
    if [[ $? == 0 ]]; then
        echo -e "${green}z-ui 设置开机自启成功${plain}"
    else
        echo -e "${red}z-ui 设置开机自启失败${plain}"
    fi

    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

disable() {
    systemctl disable z-ui
    if [[ $? == 0 ]]; then
        echo -e "${green}z-ui 取消开机自启成功${plain}"
    else
        echo -e "${red}z-ui 取消开机自启失败${plain}"
    fi

    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

show_log() {
    journalctl -u z-ui.service -e --no-pager -f
    if [[ $# == 0 ]]; then
        before_show_menu
    fi
}

migrate_v2_ui() {
    /usr/local/z-ui/z-ui v2-ui

    before_show_menu
}

install_bbr() {
    # temporary workaround for installing bbr
    bash <(curl -L -s https://raw.githubusercontent.com/teddysun/across/master/bbr.sh)
    echo ""
    before_show_menu
}

update_shell() {
    wget -O /usr/bin/z-ui -N --no-check-certificate https://github.com/JamesZheng201141/z-ui/raw/main/z-ui.sh
    if [[ $? != 0 ]]; then
        echo ""
        echo -e "${red}下载脚本失败，请检查本机能否连接 Github${plain}"
        before_show_menu
    else
        chmod +x /usr/bin/z-ui
        echo -e "${green}升级脚本成功，请重新运行脚本${plain}" && exit 0
    fi
}

# 0: running, 1: not running, 2: not installed
check_status() {
    if [[ ! -f /etc/systemd/system/z-ui.service ]]; then
        return 2
    fi
    temp=$(systemctl status z-ui | grep Active | awk '{print $3}' | cut -d "(" -f2 | cut -d ")" -f1)
    if [[ x"${temp}" == x"running" ]]; then
        return 0
    else
        return 1
    fi
}

check_enabled() {
    temp=$(systemctl is-enabled z-ui)
    if [[ x"${temp}" == x"enabled" ]]; then
        return 0
    else
        return 1;
    fi
}

check_uninstall() {
    check_status
    if [[ $? != 2 ]]; then
        echo ""
        echo -e "${red}面板已安装，请不要重复安装${plain}"
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 1
    else
        return 0
    fi
}

check_install() {
    check_status
    if [[ $? == 2 ]]; then
        echo ""
        echo -e "${red}请先安装面板${plain}"
        if [[ $# == 0 ]]; then
            before_show_menu
        fi
        return 1
    else
        return 0
    fi
}

show_status() {
    check_status
    case $? in
        0)
            echo -e "面板状态: ${green}已运行${plain}"
            show_enable_status
            ;;
        1)
            echo -e "面板状态: ${yellow}未运行${plain}"
            show_enable_status
            ;;
        2)
            echo -e "面板状态: ${red}未安装${plain}"
    esac
    show_xray_status
}

show_enable_status() {
    check_enabled
    if [[ $? == 0 ]]; then
        echo -e "是否开机自启: ${green}是${plain}"
    else
        echo -e "是否开机自启: ${red}否${plain}"
    fi
}

check_xray_status() {
    count=$(ps -ef | grep "xray-linux" | grep -v "grep" | wc -l)
    if [[ count -ne 0 ]]; then
        return 0
    else
        return 1
    fi
}

show_xray_status() {
    check_xray_status
    if [[ $? == 0 ]]; then
        echo -e "xray 状态: ${green}运行${plain}"
    else
        echo -e "xray 状态: ${red}未运行${plain}"
    fi
}

show_usage() {
    echo "z-ui 管理脚本使用方法: "
    echo "------------------------------------------"
    echo "z-ui              - 显示管理菜单 (功能更多)"
    echo "z-ui start        - 启动 z-ui 面板"
    echo "z-ui stop         - 停止 z-ui 面板"
    echo "z-ui restart      - 重启 z-ui 面板"
    echo "z-ui status       - 查看 z-ui 状态"
    echo "z-ui enable       - 设置 z-ui 开机自启"
    echo "z-ui disable      - 取消 z-ui 开机自启"
    echo "z-ui log          - 查看 z-ui 日志"
    echo "z-ui update       - 从 GitHub 更新 z-ui，不修改 X-ray"
    echo "z-ui xray         - 从 GitHub 切换 X-ray 版本"
    echo "z-ui v2-ui        - 迁移本机器的 v2-ui 账号数据至 z-ui"
    echo "z-ui install      - 安装 z-ui 面板"
    echo "z-ui uninstall    - 卸载 z-ui 面板"
    echo "------------------------------------------"
}

show_menu() {
    local zui_version
    if [[ -x /usr/local/z-ui/z-ui ]]; then
        zui_version=$(/usr/local/z-ui/z-ui -v 2>/dev/null)
    fi
    echo -e "
  ${green}z-ui ${zui_version} 面板管理脚本${plain}
  ${green}0.${plain} 退出脚本
————————————————
  ${green}1.${plain} 安装 z-ui
  ${green}2.${plain} 更新 z-ui（GitHub）
  ${green}3.${plain} 卸载 z-ui
————————————————
 ${green}15.${plain} 切换 X-ray 版本（GitHub，独立更新）
————————————————
  ${green}4.${plain} 修改用户名密码
  ${green}5.${plain} 重置面板设置
  ${green}6.${plain} 设置面板端口
————————————————
  ${green}7.${plain} 启动 z-ui
  ${green}8.${plain} 停止 z-ui
  ${green}9.${plain} 重启 z-ui
 ${green}10.${plain} 查看 z-ui 状态
 ${green}11.${plain} 查看 z-ui 日志
————————————————
 ${green}12.${plain} 设置 z-ui 开机自启
 ${green}13.${plain} 取消 z-ui 开机自启
————————————————
 ${green}14.${plain} 一键安装 bbr (最新内核)
 "
    show_status
    echo && read -p "请输入选择 [0-15]: " num

    case "${num}" in
        0) exit 0
        ;;
        1) check_uninstall && install
        ;;
        2) check_install && update
        ;;
        3) check_install && uninstall
        ;;
        4) check_install && reset_user
        ;;
        5) check_install && reset_config
        ;;
        6) check_install && set_port
        ;;
        7) check_install && start
        ;;
        8) check_install && stop
        ;;
        9) check_install && restart
        ;;
        10) check_install && status
        ;;
        11) check_install && show_log
        ;;
        12) check_install && enable
        ;;
        13) check_install && disable
        ;;
        14) install_bbr
        ;;
        15) check_install && set_xray_version
        ;;
        *) echo -e "${red}请输入正确的数字 [0-15]${plain}"
        ;;
    esac
}


if [[ $# > 0 ]]; then
    case $1 in
        "start") check_install 0 && start 0
        ;;
        "stop") check_install 0 && stop 0
        ;;
        "restart") check_install 0 && restart 0
        ;;
        "status") check_install 0 && status 0
        ;;
        "enable") check_install 0 && enable 0
        ;;
        "disable") check_install 0 && disable 0
        ;;
        "log") check_install 0 && show_log 0
        ;;
        "v2-ui") check_install 0 && migrate_v2_ui 0
        ;;
        "update") check_install 0 && update 0
        ;;
        "xray") check_install 0 && set_xray_version 0
        ;;
        "install") check_uninstall 0 && install 0
        ;;
        "uninstall") check_install 0 && uninstall 0
        ;;
        *) show_usage
    esac
else
    show_menu
fi
