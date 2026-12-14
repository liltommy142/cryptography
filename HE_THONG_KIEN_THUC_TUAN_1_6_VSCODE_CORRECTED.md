# HỆ THỐNG KIẾN THỨC GIẢI BÀI TẬP TUẦN 1-6

Môn: **Nhập môn Mã hóa - Mật mã**

Tài liệu này hệ thống đúng phần kiến thức cần dùng cho sáu phiếu bài tập, theo thứ tự:

> Khái niệm → định lý/công thức → quy trình giải → khung chứng minh → bài tập áp dụng → lỗi thường gặp.

---

## 0. Bản đồ kiến thức

```text
Tuần 1: Chia hết, gcd, Euclide, Bézout
   ↓
Tuần 2: Đồng dư, nghịch đảo, CRT, Fermat nhỏ
   ↓
Tuần 3: Nhóm, nhóm cyclic, cấp phần tử, Lagrange
   ↓
Tuần 4: Vành, phần tử khả nghịch, miền nguyên, trường
   ↓
Tuần 5: Vành đa thức, phép chia, gcd và Bézout đa thức
   ↓
Tuần 6: Bất khả quy, CRT đa thức, tích chập vòng
```

Ba ý xuyên suốt:

1. **Tìm nghịch đảo** luôn quay về một đẳng thức Bézout.
2. **Giải đồng dư/CRT** cần kiểm tra điều kiện gcd trước khi chia hoặc lấy nghịch đảo.
3. **Thuật toán trên đa thức** giống thuật toán trên số nguyên khi hệ số nằm trong một trường.

---

## 1. Ký hiệu dùng chung

| Ký hiệu | Ý nghĩa |
|---|---|
| $a\mid b$ | $a$ là ước của $b$ (hay $b$ chia hết cho $a$), tức tồn tại $k\in\mathbb Z$ sao cho $b=ak$ |
| $a\nmid b$ | $a$ không là ước của $b$ (hay $b$ không chia hết cho $a$) |
| $\gcd(a,b)$ hoặc $(a,b)$ | ước chung lớn nhất của $a,b$ |
| $a\equiv b\pmod n$ | $n\mid(a-b)$ |
| $\mathbb Z_n$ | các lớp thặng dư modulo $n$ |
| $\mathbb Z_n^*$ | các phần tử khả nghịch modulo $n$ |
| $\varphi(n)$ | số phần tử của $\mathbb Z_n^*$ |
| $\operatorname{ord}(a)$ | cấp của phần tử $a$ trong một nhóm |
| $R\lbrack x\rbrack$ | vành đa thức một biến với hệ số trong $R$ |
| $f\equiv g\pmod h$ | $h\mid(f-g)$ trong vành đa thức |

Quy tắc trình bày bài tính:

- Không chỉ ghi đáp số; phải ghi phép chia, phép biến đổi hoặc định lý được dùng.
- Khi làm việc modulo $n$, mọi hệ số cuối cùng nên đưa về một đại diện trong $\{0,1,\ldots,n-1\}$.
- Chỉ được “chia hai vế” cho $a$ modulo $n$ khi $a$ khả nghịch, tức $\gcd(a,n)=1$.

---

# TUẦN 1 - CHIA HẾT, EUCLIDE VÀ BÉZOUT

## 2. Chia hết và số nguyên tố

### 2.1. Các tính chất cơ bản

Với $a,b,c\in\mathbb Z$:

- Nếu $a\mid b$ và $a\mid c$, thì $a\mid (ub+vc)$ với mọi $u,v\in\mathbb Z$.
- Nếu $a\mid b$ và $b\mid c$, thì $a\mid c$.
- Nếu $a\mid b$ và $b\ne 0$, thì $|a|\le |b|$.
- Nếu $p$ là số nguyên tố và $p\mid ab$, thì $p\mid a$ hoặc $p\mid b$.

### 2.2. Hợp số có ước nguyên tố không vượt quá căn bậc hai

Nếu $n$ là hợp số thì tồn tại $a,b\in\mathbb N$, $1<a\le b<n$, sao cho

$$
n=ab.
$$

Vì $a\le b$, ta có

$$
a^2\le ab=n \quad\Rightarrow\quad a\le\sqrt n.
$$

Lấy một ước nguyên tố $p\mid a$, suy ra

$$
p\le a\le\sqrt n.
$$

Đây là khung chứng minh cho **Bài 1 tuần 1**. Nếu đề ghi “nhỏ hơn $\sqrt n$” thì cần chú ý trường hợp $n=p^2$: khi đó ước nguyên tố nhỏ nhất bằng đúng $\sqrt n$. Mệnh đề luôn đúng ở dạng $p\le\sqrt n$.

---

## 3. Thuật toán Euclide

### 3.1. Định lý phép chia

Với $a\in\mathbb Z$, $b\in\mathbb Z_{>0}$, tồn tại duy nhất $q,r\in\mathbb Z$ sao cho

$$
a=bq+r,\qquad 0\le r<b.
$$

Tính chất then chốt:

$$
\gcd(a,b)=\gcd(b,a\bmod b).
$$

Lý do: tập ước chung của $a,b$ giống tập ước chung của $b,r=a-bq$.

### 3.2. Quy trình Euclide

Giả sử $a>b>0$:

$$
\begin{aligned}
a&=bq_1+r_1, &&0\le r_1<b,\\
b&=r_1q_2+r_2, &&0\le r_2<r_1,\\
&\vdots\\
r_{k-2}&=r_{k-1}q_k+r_k,\\
r_{k-1}&=r_kq_{k+1}+0.
\end{aligned}
$$

Khi đó

$$
\gcd(a,b)=r_k.
$$

### 3.3. Mẫu trình bày

Ví dụ tìm $\gcd(252,198)$:

$$
\begin{aligned}
252&=198\cdot1+54,\\
198&=54\cdot3+36,\\
54&=36\cdot1+18,\\
36&=18\cdot2.
\end{aligned}
$$

Vậy $\gcd(252,198)=18$.

Áp dụng trực tiếp cho **Bài 2 tuần 1**.

---

## 4. Thuật toán Euclide mở rộng

### 4.1. Định lý Bézout

Với $a,b\in\mathbb Z$, không đồng thời bằng $0$, tồn tại $x,y\in\mathbb Z$ sao cho

$$
ax+by=\gcd(a,b).
$$

### 4.2. Cách thế ngược

Từ ví dụ trên:

$$
18=54-36.
$$

Mà

$$
36=198-54\cdot3,\qquad 54=252-198.
$$

Thế ngược:

$$
\begin{aligned}
18
&=54-(198-3\cdot54)\\
&=4\cdot54-198\\
&=4(252-198)-198\\
&=4\cdot252-5\cdot198.
\end{aligned}
$$

Do đó một nghiệm Bézout là

$$
(x,y)=(4,-5).
$$

### 4.3. Công thức lặp để cài đặt

Khởi tạo:

$$
\begin{array}{c|ccc}
&r&s&t\\ \hline
\text{dòng 0}&a&1&0\\
\text{dòng 1}&b&0&1
\end{array}
$$

Mỗi bước đặt $q=\lfloor r_0/r_1\rfloor$, rồi cập nhật:

$$
\begin{aligned}
(r_0,r_1)&\leftarrow(r_1,r_0-qr_1),\\
(s_0,s_1)&\leftarrow(s_1,s_0-qs_1),\\
(t_0,t_1)&\leftarrow(t_1,t_0-qt_1).
\end{aligned}
$$

Bất biến:

$$
r_i=s_i a+t_i b.
$$

Khi $r_1=0$, trả về

$$
\gcd(a,b)=r_0,\qquad x=s_0,\qquad y=t_0.
$$

Áp dụng cho **Bài 3 và Bài 6 tuần 1**.

### 4.4. Tất cả nghiệm Bézout

Nếu

$$
ax_0+by_0=d,\qquad d=\gcd(a,b),
$$

thì tất cả nghiệm nguyên là

$$
\boxed{
x=x_0+k\frac{b}{d},\qquad
y=y_0-k\frac{a}{d},\qquad k\in\mathbb Z.
}
$$

Muốn tìm $x>0$ nhỏ nhất, lấy phần dư dương nhỏ nhất của $x_0$ modulo $b/d$:

$$
x_{\min}=x_0\bmod \frac{|b|}{d}.
$$

Nếu phần dư bằng $0$ mà đề yêu cầu $x>0$, lấy $x_{min}=|b|/d$.

Đây là công cụ cho **Bài 7 tuần 1**.

---

## 5. Độ phức tạp của Euclide

Hai tầng cần phân biệt:

1. **Số vòng lặp:** $O(\log a)$, do số dư giảm nhanh; trường hợp chậm nhất liên quan đến các số Fibonacci.
2. **Chi phí bit mỗi phép chia:** với các số có $O(\log a)$ bit, phép chia dài cổ điển tốn tối đa $O((\log a)^2)$ phép toán bit.

Suy ra chặn thô:

$$
O(\log a)\cdot O((\log a)^2)
=O((\log a)^3).
$$

Khung trình bày cho **Bài 4 tuần 1**:

- Chứng minh số bước Euclide là $O(\log a)$.
- Chặn độ dài các số trung gian bởi $O(\log a)$ bit.
- Nhân số bước với chi phí một phép chia bit.

---

## 6. Thuật toán gcd nhị phân

Các đẳng thức đúng với $a,b>0$:

$$
\gcd(a,b)=
\begin{cases}
a, & a=b,\\
2\gcd(a/2,b/2), & a,b\text{ đều chẵn},\\
\gcd(a/2,b), & a\text{ chẵn},b\text{ lẻ},\\
\gcd(a,b/2), & a\text{ lẻ},b\text{ chẵn},\\
\gcd(|a-b|,\min(a,b)), & a,b\text{ đều lẻ}.
\end{cases}
$$

Ý tưởng chứng minh:

- Hai số đều chẵn thì cùng chứa một thừa số $2$.
- Một số chẵn, một số lẻ thì gcd là số lẻ; bỏ thừa số $2$ ở số chẵn không đổi gcd.
- $\gcd(a,b)=\gcd(a-b,b)$ vì các ước chung không đổi.

Áp dụng cho **Bài 5 tuần 1**. Phiếu bài tập chỉ ghi một số nhánh; khi cài đặt cần thêm nhánh đối xứng $a$ lẻ, $b$ chẵn và xử lý thứ tự $a,b$.

---

## 7. Checklist tuần 1

- [ ] Nhận ra khi nào cần Euclide, khi nào cần Euclide mở rộng.
- [ ] Viết đủ các phép chia có dư.
- [ ] Thế ngược đúng dấu để tìm hệ số Bézout.
- [ ] Biết mô tả tất cả nghiệm $ax+by=d$.
- [ ] Phân biệt số vòng lặp và số phép tính bit.
- [ ] Khi chứng minh gcd nhị phân, chứng minh hai chiều về tập ước chung.

---

# TUẦN 2 - ĐỒNG DƯ, NGHỊCH ĐẢO VÀ CRT

## 8. Đồng dư

### 8.1. Định nghĩa

$$
a\equiv b\pmod n
\iff n\mid(a-b).
$$

Nếu $a\equiv b\pmod n$ và $c\equiv d\pmod n$, thì

$$
a+c\equiv b+d\pmod n,
$$

$$
ac\equiv bd\pmod n.
$$

### 8.2. Phương trình đồng dư tuyến tính

Xét

$$
ax\equiv b\pmod n.
$$

Đặt

$$
d=\gcd(a,n).
$$

Kết luận:

- Có nghiệm khi và chỉ khi $d\mid b$.
- Nếu có nghiệm thì có đúng $d$ nghiệm phân biệt modulo $n$.

Sau khi chia cho $d$:

$$
\frac ad x\equiv\frac bd\pmod{n/d}.
$$

Vì $\gcd(a/d,n/d)=1$, tồn tại nghịch đảo $(a/d)^{-1}$, nên

$$
x\equiv \frac bd\left(\frac ad\right)^{-1}\pmod{n/d}.
$$

Trong modulo $n$, các nghiệm là

$$
x=x_0+k\frac nd,\qquad k=0,1,\ldots,d-1.
$$

### 8.3. Cây quyết định

```text
ax ≡ b (mod n)
   |
   +-- Tính d = gcd(a,n)
         |
         +-- d không chia b → vô nghiệm
         |
         +-- d chia b → chia cả a,b,n cho d
                            |
                            +-- lấy nghịch đảo của a/d modulo n/d
                            +-- tìm x0
                            +-- liệt kê d nghiệm modulo n
```

Áp dụng cho **Bài 1 tuần 2**.

---

## 9. Nghịch đảo modulo

### 9.1. Điều kiện tồn tại

Phần tử $a$ có nghịch đảo modulo $n$ khi và chỉ khi

$$
\gcd(a,n)=1.
$$

Nếu Euclide mở rộng cho

$$
ax+ny=1,
$$

thì

$$
a^{-1}\equiv x\pmod n.
$$

### 9.2. Dùng định lý Fermat nhỏ

Nếu $p$ là số nguyên tố và $p\nmid a$, thì

$$
a^{p-1}\equiv1\pmod p.
$$

Do đó

$$
\boxed{a^{-1}\equiv a^{p-2}\pmod p.}
$$

Để tính lũy thừa lớn, dùng bình phương và nhân:

```text
power_mod(a, e, n):
    result = 1
    a = a mod n
    while e > 0:
        if e lẻ: result = result*a mod n
        a = a*a mod n
        e = floor(e/2)
    return result
```

Áp dụng hai cách cho **Bài 3 tuần 2**.

Lưu ý: cách Fermat nhỏ chỉ áp dụng trực tiếp khi mô-đun $p$ là số nguyên tố.

---

## 10. Định lý thặng dư Trung Hoa - CRT

### 10.1. Trường hợp các mô-đun đôi một nguyên tố cùng nhau

Xét hệ

$$
x\equiv a_i\pmod{n_i},\qquad i=1,\ldots,k,
$$

với

$$
\gcd(n_i,n_j)=1\quad(i\ne j).
$$

Đặt

$$
N=n_1n_2\cdots n_k,\qquad N_i=\frac N{n_i}.
$$

Tìm $M_i$ sao cho

$$
N_iM_i\equiv1\pmod{n_i}.
$$

Một nghiệm là

$$
\boxed{x\equiv\sum_{i=1}^k a_iN_iM_i\pmod N.}
$$

### 10.2. Ghép từng cặp

Với

$$
x\equiv a\pmod m,\qquad x\equiv b\pmod n,
$$

đặt $x=a+mt$. Thay vào phương trình hai:

$$
mt\equiv b-a\pmod n.
$$

Giải phương trình tuyến tính theo $t$, rồi thế lại vào $x=a+mt$.

Cách ghép từng cặp thường ít sai số hơn khi làm tay.

### 10.3. Trường hợp tổng quát

Nếu $m,n$ không nguyên tố cùng nhau, hệ hai phương trình có nghiệm khi và chỉ khi

$$
a\equiv b\pmod{\gcd(m,n)}.
$$

Nếu có nghiệm, nghiệm là duy nhất modulo

$$
\operatorname{lcm}(m,n).
$$

Áp dụng cho **Bài 2 tuần 2**. Trong phiếu bài tập, các mô-đun của từng hệ đều đôi một nguyên tố cùng nhau.

---

## 11. Phá hệ mã nhân bằng gcd

Nếu hai bản mã có dạng

$$
c_1=km_1,\qquad c_2=km_2,
$$

thì

$$
\gcd(c_1,c_2)=k\gcd(m_1,m_2).
$$

Nếu $\gcd(m_1,m_2)=1$, ta thu được ngay

$$
k=\gcd(c_1,c_2).
$$

Nếu không biết $\gcd(m_1,m_2)$, gcd của hai bản mã chỉ chắc chắn là một bội của $k$. Vì đề cho $k$ là số nguyên tố lớn, sau khi tính gcd cần kiểm tra:

- gcd có nguyên tố hay không;
- gcd có chia hết cả hai bản mã hay không;
- thương $c_1/k,c_2/k$ có hợp lý hay không.

Đây là mô hình của **Bài 4 tuần 2**.

---

## 12. Checklist tuần 2

- [ ] Trước khi lấy nghịch đảo, luôn kiểm tra gcd.
- [ ] Phương trình $ax\equiv b\pmod n$ có thể vô nghiệm hoặc có nhiều nghiệm.
- [ ] Sau khi dùng CRT, ghi mô-đun của lớp nghiệm cuối cùng.
- [ ] Không dùng Fermat nhỏ khi mô-đun không được biết là nguyên tố.
- [ ] Với lũy thừa lớn, dùng bình phương và nhân, không tính số nguyên khổng lồ trước.

---

# TUẦN 3 - NHÓM VÀ NHÓM CYCLIC

## 13. Định nghĩa nhóm

Một tập $G$ với phép toán $\circ$ là một nhóm nếu thỏa:

1. **Đóng:** $a,b\in G\Rightarrow a\circ b\in G$.
2. **Kết hợp:** $(a\circ b)\circ c=a\circ(b\circ c)$.
3. **Đơn vị:** tồn tại $e\in G$ sao cho $e\circ a=a\circ e=a$.
4. **Nghịch đảo:** với mỗi $a\in G$, tồn tại $a^{-1}\in G$ sao cho
   $a\circ a^{-1}=a^{-1}\circ a=e$.

Nếu còn có $a\circ b=b\circ a$, nhóm là nhóm Abel/giao hoán.

### 13.1. Khung chứng minh một cấu trúc là nhóm

Không được chỉ nói “hiển nhiên”. Viết theo đúng bốn mục:

```text
(1) Đóng: lấy a,b tùy ý và chứng minh a∘b vẫn thuộc G.
(2) Kết hợp: tính hai vế với a,b,c tùy ý.
(3) Đơn vị: giải e∘a=a và a∘e=a.
(4) Nghịch đảo: với a tùy ý, tìm phần tử b sao cho a∘b=b∘a=e.
```

Với phép toán định nghĩa theo từng trường hợp, nên lập bảng theo tính chẵn/lẻ hoặc theo các trường hợp có thể xảy ra.

Áp dụng cho **Bài 1 tuần 3**.

---

## 14. Hai nhóm modulo quan trọng

### 14.1. Nhóm cộng $(\mathbb Z_n,+)$

- Đơn vị: $0$.
- Nghịch đảo của $a$: $-a\equiv n-a\pmod n$.
- Cấp của nhóm: $n$.
- Nhóm cyclic, được sinh bởi $1$.

Một phần tử $a\in\mathbb Z_n$ sinh cả nhóm cộng khi và chỉ khi

$$
\gcd(a,n)=1.
$$

Áp dụng cho **Bài 2 tuần 3**.

### 14.2. Nhóm nhân $\mathbb Z_n^*$

Định nghĩa đúng:

$$
\mathbb Z_n^*=\{a\in\mathbb Z_n:\gcd(a,n)=1\}.
$$

Với phép nhân modulo $n$:

- Đơn vị: $1$.
- Mỗi phần tử có nghịch đảo vì gcd bằng $1$.
- Cấp nhóm:

$$
|\mathbb Z_n^*|=\varphi(n).
$$

Nếu

$$
n=\prod_{i=1}^r p_i^{\alpha_i},
$$

thì

$$
\varphi(n)=n\prod_{i=1}^r\left(1-\frac1{p_i}\right).
$$

Đặc biệt, nếu $p$ nguyên tố:

$$
\mathbb Z_p^*=\{1,2,\ldots,p-1\},\qquad |\mathbb Z_p^*|=p-1.
$$

Phiếu **Bài 3 tuần 3** có chỗ ghi $(\mathbb Z_n,\circ)$; cấu trúc đúng cần chứng minh là $(\mathbb Z_n^*,\circ)$. Toàn bộ $\mathbb Z_n$ không là nhóm nhân vì $0$ không có nghịch đảo.

---

## 15. Cấp phần tử và nhóm cyclic

### 15.1. Cấp phần tử

Cấp của $a\in G$ là số nguyên dương nhỏ nhất $r$ sao cho

$$
a^r=e.
$$

Nếu không có $r$, $a$ có cấp vô hạn.

Trong nhóm hữu hạn:

$$
\operatorname{ord}(a)\mid |G|.
$$

### 15.2. Nhóm cyclic

Nhóm $G$ cyclic nếu tồn tại $g\in G$ sao cho

$$
G=\langle g\rangle=\{g^k:k\in\mathbb Z\}.
$$

$g$ gọi là phần tử sinh.

### 15.3. Cách tìm phần tử sinh trong nhóm nhỏ

Với mỗi ứng viên $g$:

1. Tính $g,g^2,g^3,\ldots$ modulo $n$.
2. Dừng khi gặp $1$.
3. Nếu số mũ nhỏ nhất cho $1$ bằng $|G|$, thì $g$ là phần tử sinh.

Cách nhanh hơn: nếu $|G|=N$, phân tích $N$. $g$ là phần tử sinh khi và chỉ khi

$$
g^{N/q}\ne e
$$

với mọi ước nguyên tố $q\mid N$.

Áp dụng cho **Bài 4 tuần 3**.

---

## 16. Cấp của $a^k$ trong nhóm cyclic

Giả sử $a$ có cấp $n$, đặt

$$
b=a^k,\qquad d=\gcd(n,k).
$$

Ta cần tìm số dương nhỏ nhất $m$ sao cho

$$
b^m=e.
$$

Biến đổi:

$$
b^m=e
\iff a^{km}=e
\iff n\mid km.
$$

Viết $n=dn'$, $k=dk'$, với $\gcd(n',k')=1$. Khi đó

$$
n\mid km
\iff n'\mid m.
$$

Số $m>0$ nhỏ nhất là $n'$. Do đó

$$
\boxed{
\operatorname{ord}(a^k)=\frac n{\gcd(n,k)}.
}
$$

Hệ quả:

$$
a^k\text{ sinh }G
\iff \operatorname{ord}(a^k)=n
\iff \gcd(n,k)=1.
$$

Đây là toàn bộ lõi của **Bài 5 tuần 3**.

---

## 17. Cấp của tích hai phần tử giao hoán

Giả sử

$$
\operatorname{ord}(a)=r,\qquad
\operatorname{ord}(b)=s,\qquad
\gcd(r,s)=1,\qquad ab=ba.
$$

Vì $a,b$ giao hoán:

$$
(ab)^{rs}=a^{rs}b^{rs}=e.
$$

Do đó $\operatorname{ord}(ab)\mid rs$.

Giả sử $(ab)^m=e$. Khi đó

$$
a^m=b^{-m}.
$$

Phần tử này vừa thuộc $\langle a\rangle$, vừa thuộc $\langle b\rangle$. Cấp của nó chia cả $r$ và $s$, nên bằng $1$. Vì thế

$$
a^m=b^m=e.
$$

Suy ra

$$
r\mid m,\qquad s\mid m.
$$

Do $\gcd(r,s)=1$, ta có $rs\mid m$. Vậy

$$
\boxed{\operatorname{ord}(ab)=rs.}
$$

Áp dụng cho **Bài 6 tuần 3**.

---

## 18. Tồn tại căn bậc $m$ trong nhóm hữu hạn

Cho $|G|=n$ và $\gcd(m,n)=1$. Theo Bézout, tồn tại $u,v\in\mathbb Z$ sao cho

$$
mu+nv=1.
$$

Với $h\in G$, đặt

$$
g=h^u.
$$

Theo Lagrange, $h^n=e$. Khi đó

$$
g^m=h^{um}=h^{1-nv}=h(h^n)^{-v}=h.
$$

Vậy mọi $h$ đều có một căn bậc $m$. Đây là lời giải mẫu cho **Bài 7 tuần 3**.

---

## 19. Fermat nhỏ và Euler bằng ngôn ngữ nhóm

### 19.1. Định lý Euler

Nếu $\gcd(a,n)=1$, thì $a\in\mathbb Z_n^*$. Theo Lagrange:

$$
a^{|\mathbb Z_n^*|}=1.
$$

Vì $|\mathbb Z_n^*|=\varphi(n)$:

$$
\boxed{a^{\varphi(n)}\equiv1\pmod n.}
$$

### 19.2. Định lý Fermat nhỏ

Với $p$ nguyên tố, $|\mathbb Z_p^*|=p-1$. Nếu $p\nmid a$:

$$
\boxed{a^{p-1}\equiv1\pmod p.}
$$

Nhân hai vế với $a$, ta có dạng đúng với mọi $a\in\mathbb Z$:

$$
\boxed{a^p\equiv a\pmod p.}
$$

Áp dụng cho **Bài 8 tuần 3**.

---

## 20. Checklist tuần 3

- [ ] Khi chứng minh nhóm, kiểm tra đủ đóng, kết hợp, đơn vị, nghịch đảo.
- [ ] Phân biệt $\mathbb Z_n$ nhóm cộng và $\mathbb Z_n^*$ nhóm nhân.
- [ ] Cấp phần tử phải là số mũ dương nhỏ nhất.
- [ ] Dùng Lagrange: cấp phần tử chia cấp nhóm.
- [ ] Với $\operatorname{ord}(ab)$, điều kiện $ab=ba$ là thiết yếu.

---

# TUẦN 4 - VÀNH, MIỀN NGUYÊN VÀ TRƯỜNG

## 21. Định nghĩa và quan hệ

### 21.1. Vành

$(R,+,\cdot)$ là một vành nếu:

1. $(R,+)$ là nhóm Abel.
2. Phép nhân có tính kết hợp.
3. Phép nhân phân phối đối với phép cộng ở hai phía.

Nếu phép nhân giao hoán, gọi là vành giao hoán. Nếu có phần tử $1$ sao cho $1a=a1=a$, gọi là vành có đơn vị.

### 21.2. Ước của không

Trong vành giao hoán, $a\ne0$ là ước của không nếu tồn tại $b\ne0$ sao cho

$$
ab=0.
$$

### 21.3. Miền nguyên

Miền nguyên là vành giao hoán, có $1\ne0$, và không có ước của không.

Trong miền nguyên có luật khử:

$$
ab=ac, a\ne0 \Rightarrow b=c.
$$

### 21.4. Trường

Trường là vành giao hoán có $1\ne0$, trong đó mọi phần tử khác $0$ đều có nghịch đảo nhân.

Quan hệ:

```text
Trường ⇒ miền nguyên ⇒ vành giao hoán có đơn vị.
```

Chiều ngược lại nói chung sai. Tuy nhiên:

$$
\text{Mọi miền nguyên hữu hạn đều là trường.}
$$

---

## 22. Chứng minh $\mathbb Z_n$ là vành

Với phép cộng và nhân modulo $n$:

- Phép cộng tạo thành nhóm Abel.
- Phép nhân đóng, kết hợp.
- Nhân phân phối với cộng.
- Đơn vị nhân là lớp $[1]$.

Các tính chất được kế thừa từ phép cộng và nhân số nguyên, sau đó lấy lớp modulo $n$.

Áp dụng cho **Bài 1 tuần 4**.

---

## 23. Phần tử khả nghịch trong $\mathbb Z_n$

### 23.1. Định lý

$$
\boxed{
\lbrack x\rbrack\in\mathbb Z_n\text{ khả nghịch}
\iff \gcd(x,n)=1.
}
$$

### 23.2. Chiều thuận

Nếu $\lbrack x\rbrack$ khả nghịch, tồn tại $y$ sao cho

$$
xy\equiv1\pmod n.
$$

Suy ra tồn tại $k$ sao cho

$$
xy-nk=1.
$$

Mọi ước chung của $x,n$ phải chia $1$, nên $\gcd(x,n)=1$.

### 23.3. Chiều đảo

Nếu $\gcd(x,n)=1$, theo Bézout tồn tại $u,v$ sao cho

$$
xu+nv=1.
$$

Lấy modulo $n$:

$$
xu\equiv1\pmod n.
$$

Vậy $[u]$ là nghịch đảo của $\lbrack x\rbrack$.

Áp dụng cho **Bài 2 tuần 4**.

---

## 24. Vành đa thức $\mathbb Z\lbrack x\rbrack$

Muốn chứng minh $\mathbb Z\lbrack x\rbrack$ là vành giao hoán có đơn vị:

1. Tổng hai đa thức hệ số nguyên vẫn có hệ số nguyên.
2. $(\mathbb Z\lbrack x\rbrack,+)$ là nhóm Abel; đa thức $0$ là đơn vị cộng, $-f$ là nghịch đảo cộng.
3. Tích hai đa thức hệ số nguyên vẫn có hệ số nguyên.
4. Phép nhân đa thức kết hợp và giao hoán.
5. Phép nhân phân phối với phép cộng.
6. Đa thức hằng $1$ là đơn vị nhân.

Áp dụng cho **Bài 3 tuần 4**.

---

## 25. Giải phương trình trên $\mathbb Z_n$

Ví dụ dạng **Bài 4 tuần 4**:

$$
x^2+14\equiv0\pmod{15}
\iff x^2\equiv1\pmod{15}.
$$

Có hai cách:

### Cách 1 - thử các lớp thặng dư

Phù hợp khi $n$ nhỏ: thử $x=0,1,\ldots,n-1$.

### Cách 2 - CRT

Vì $15=3\cdot5$:

$$
x^2\equiv1\pmod3,\qquad x^2\equiv1\pmod5.
$$

Trên mỗi trường $\mathbb Z_p$:

$$
x^2\equiv1\pmod p
\iff (x-1)(x+1)\equiv0\pmod p
\iff x\equiv\pm1\pmod p.
$$

Ghép $2\times2=4$ tổ hợp dấu bằng CRT, thu được bốn nghiệm modulo $15$.

Điểm quan trọng: trên $\mathbb Z_{15}$, từ

$$
(x-1)(x+1)=0
$$

không được kết luận ngay $x=1$ hoặc $x=-1$, vì $\mathbb Z_{15}$ có ước của không.

---

## 26. Khi nào $\mathbb Z_n$ là miền nguyên hoặc trường?

Định lý:

$$
\boxed{
\mathbb Z_n\text{ là miền nguyên}
\iff n\text{ nguyên tố}
\iff \mathbb Z_n\text{ là trường}.
}
$$

### 26.1. Nếu $n=p$ nguyên tố

Với mọi $a\ne0\pmod p$:

$$
\gcd(a,p)=1.
$$

Do đó mọi phần tử khác $0$ đều khả nghịch, nên $\mathbb Z_p$ là trường, suy ra là miền nguyên.

### 26.2. Nếu $n$ hợp số

Viết

$$
n=ab,\qquad 1<a,b<n.
$$

Trong $\mathbb Z_n$:

$$
[a]\ne[0],\qquad[b]\ne[0],\qquad[a][b]=[n]=[0].
$$

Vậy có ước của không; $\mathbb Z_n$ không là miền nguyên và không là trường.

Áp dụng cho **Bài 5, 6, 7 tuần 4**.

---

## 27. Checklist tuần 4

- [ ] Miền nguyên phải là vành giao hoán có đơn vị và không có ước của không.
- [ ] Trường yêu cầu mọi phần tử khác $0$ có nghịch đảo.
- [ ] Trong $\mathbb Z_n$, khả nghịch tương đương gcd bằng $1$.
- [ ] Khi $n$ hợp số, dùng một phân tích $n=ab$ để tạo ước của không.
- [ ] Không dùng luật tích bằng $0$ trong vành có ước của không.

---

# TUẦN 5 - VÀNH ĐA THỨC VÀ THUẬT TOÁN EUCLIDE

## 28. Phép toán trong $R\lbrack x\rbrack$

Cho

$$
f(x)=\sum_{i=0}^m a_ix^i,\qquad
g(x)=\sum_{j=0}^n b_jx^j.
$$

### 28.1. Cộng

$$
(f+g)(x)=\sum_k(a_k+b_k)x^k.
$$

### 28.2. Nhân

$$
f(x)g(x)=\sum_{k=0}^{m+n}c_kx^k,
$$

trong đó

$$
\boxed{c_k=\sum_{i+j=k}a_ib_j.}
$$

Nếu $R=\mathbb Z_n$, sau mỗi phép cộng/nhân hệ số phải lấy modulo $n$.

Mẫu làm **Bài 1 và Bài 2 tuần 5**:

1. Nhân phân phối như đa thức thông thường.
2. Gom các hạng cùng bậc.
3. Rút gọn từng hệ số modulo $n$.

### 28.3. Ước của không trong $R\lbrack x\rbrack$

Nếu $R$ có ước của không thì $R\lbrack x\rbrack$ cũng có ước của không. Ví dụ trong $\mathbb Z_6\lbrack x\rbrack$, hai đa thức hằng khác $0$:

$$
2\cdot3\equiv0\pmod6.
$$

Ngược lại, nếu $R$ là miền nguyên thì $R\lbrack x\rbrack$ là miền nguyên, vì

$$
\deg(fg)=\deg f+\deg g
$$

với $f,g\ne0$.

---

## 29. Phép chia đa thức

### 29.1. Định lý chia trên trường

Nếu $F$ là trường và $f,g\in F\lbrack x\rbrack$, $g\ne0$, thì tồn tại duy nhất $q,r\in F\lbrack x\rbrack$ sao cho

$$
f=qg+r,\qquad r=0\text{ hoặc }\deg r<\deg g.
$$

### 29.2. Một bước chia

Giả sử hạng đầu của số bị chia hiện tại là $a_mx^m$, hạng đầu của $g$ là $b_nx^n$. Hạng tiếp theo của thương là

$$
a_mb_n^{-1}x^{m-n}.
$$

Điểm cần nhớ: phải lấy nghịch đảo $b_n^{-1}$ trong trường hệ số.

### 29.3. Áp dụng trên $\mathbb Z_p\lbrack x\rbrack$

Vì $\mathbb Z_p$ là trường khi $p$ nguyên tố, phép chia dài hoạt động bình thường.

Quy trình cho **Bài 3 và Bài 4 tuần 5**:

1. Rút gọn hệ số âm modulo $p$.
2. Tìm nghịch đảo hệ số đầu của $g$.
3. Chọn hạng thương để khử hạng bậc cao nhất.
4. Trừ, rút gọn modulo $p$, lặp lại.
5. Kiểm tra lại $f=qg+r$ và $\deg r<\deg g$.

### 29.4. Cảnh báo về vành không phải trường

Trên $\mathbb Z_6\lbrack x\rbrack$, hệ số đầu có thể không khả nghịch. Do đó không phải mọi cặp đa thức đều thực hiện được phép chia có dư theo cách trên.

---

## 30. Euclide cho đa thức

Với $F$ là trường:

$$
\gcd(f,g)=\gcd(g,f\bmod g).
$$

Lặp:

$$
\begin{aligned}
f&=q_1g+r_1,\\
g&=q_2r_1+r_2,\\
&\vdots\\
r_{k-2}&=q_kr_{k-1}+r_k,\\
r_{k-1}&=q_{k+1}r_k.
\end{aligned}
$$

Ước chung lớn nhất thường được chuẩn hóa thành **đa thức monic**, tức hệ số đầu bằng $1$.

Nếu phần dư cuối khác $0$ là $h$ có hệ số đầu $c$, trả về

$$
\gcd(f,g)=c^{-1}h.
$$

Áp dụng cho **Bài 5 và Bài 7 tuần 5**.

Điểm rất quan trọng của Bài 7:

- Trên $\mathbb Q\lbrack x\rbrack$, mọi số hữu tỉ khác $0$ đều khả nghịch.
- Trên $\mathbb Z_3\lbrack x\rbrack$, mọi hệ số phải rút gọn modulo $3$; một đẳng thức hoặc nhân tử trên $\mathbb Q\lbrack x\rbrack$ có thể thay đổi hoàn toàn khi chuyển sang $\mathbb Z_3\lbrack x\rbrack$.

Không được tính gcd trên $\mathbb Q\lbrack x\rbrack$ rồi chỉ “lấy hệ số modulo $3$” mà không chạy lại thuật toán hoặc kiểm tra phép chia.

---

## 31. Euclide mở rộng cho đa thức

Mục tiêu tìm $P,Q\in F\lbrack x\rbrack$ sao cho

$$
P(x)f(x)+Q(x)g(x)=\gcd(f,g).
$$

Có thể thế ngược các phép chia như với số nguyên, hoặc dùng bảng lặp.

Khởi tạo:

$$
\begin{array}{c|ccc}
&r&s&t\\ \hline
0&f&1&0\\
1&g&0&1
\end{array}
$$

Nếu

$$
r_0=q r_1+r_2,
$$

thì cập nhật

$$
\begin{aligned}
r_2&=r_0-qr_1,\\
s_2&=s_0-qs_1,\\
t_2&=t_0-qt_1.
\end{aligned}
$$

Bất biến:

$$
r_i=s_if+t_ig.
$$

Áp dụng cho **Bài 6 tuần 5**.

Kiểm tra cuối cùng bắt buộc:

$$
Pf+Qg\stackrel{?}{=}\gcd(f,g).
$$

---

## 32. Checklist tuần 5

- [ ] Rút gọn hệ số theo modulo sau mỗi bước.
- [ ] Khi chia đa thức, dùng nghịch đảo của hệ số đầu.
- [ ] Phần dư phải có bậc nhỏ hơn số chia.
- [ ] Chuẩn hóa gcd thành monic nếu làm trên trường.
- [ ] Chạy riêng phép tính trong $\mathbb Q\lbrack x\rbrack$ và $\mathbb Z_p\lbrack x\rbrack$.
- [ ] Kiểm tra lại đẳng thức Bézout bằng phép nhân đa thức.

---

# TUẦN 6 - BẤT KHẢ QUY, CRT ĐA THỨC VÀ TÍCH CHẬP VÒNG

## 33. Đa thức bất khả quy

Cho $F$ là trường. Đa thức $f\in F\lbrack x\rbrack$, $\deg f\ge1$, gọi là bất khả quy nếu không thể viết

$$
f=gh
$$

với $g,h\in F\lbrack x\rbrack$ đều có bậc nhỏ hơn bậc của $f$ và lớn hơn $0$.

### 33.1. Tiêu chuẩn cho bậc 2 và bậc 3

Với $f\in F\lbrack x\rbrack$, $\deg f=2$ hoặc $3$:

$$
\boxed{
f\text{ bất khả quy trên }F
\iff f\text{ không có nghiệm trong }F.
}
$$

### 33.2. Phụ thuộc vào trường hệ số

Một đa thức có thể bất khả quy trên trường/vành này nhưng khả quy trên trường/vành khác.

Ví dụ của **Bài 1 tuần 6**:

- Trên $\mathbb Z\lbrack x\rbrack$, $x^2+1$ không có nghiệm nguyên. Theo bổ đề Gauss hoặc xét phân tích bậc nhất, nó bất khả quy trên $\mathbb Z\lbrack x\rbrack$.
- Trên $\mathbb F_2\lbrack x\rbrack$, vì $-1=1$:

$$
x^2+1=x^2+2x+1=(x+1)^2.
$$

Do đó nó khả quy trên $\mathbb F_2\lbrack x\rbrack$.

---

## 34. Nguyên tố cùng nhau và Bézout trong vành đa thức

### 34.1. Trên $F\lbrack x\rbrack$ với $F$ là trường

$f,g$ nguyên tố cùng nhau khi và chỉ khi

$$
\gcd(f,g)=1.
$$

Tương đương, tồn tại $A,B\in F\lbrack x\rbrack$ sao cho

$$
Af+Bg=1.
$$

### 34.2. Cảnh báo đặc biệt cho Bài 2 tuần 6

Đề cho

$$
f=x^2+2,\qquad g=x+1.
$$

Trong $\mathbb Z\lbrack x\rbrack$:

$$
f-(x-1)g=3.
$$

Hai đa thức không có ước chung không hằng, nên gcd theo chuẩn hóa là $1$. Tuy nhiên, **không tồn tại** $A,B\in\mathbb Z\lbrack x\rbrack$ sao cho

$$
Af+Bg=1.
$$

Thật vậy, nếu có, thay $x=-1$ ta được

$$
3A(-1)=1,
$$

vô lý trong $\mathbb Z$.

Nguyên nhân: $\mathbb Z\lbrack x\rbrack$ không phải miền Euclide/PID/miền Bézout. Vì thế phát biểu “dùng thuật toán Bézout để tạo $1$ trong $\mathbb Z\lbrack x\rbrack$” là không chính xác.

Cách trình bày hợp lý theo ý bài:

1. Chỉ ra $f-(x-1)g=3$.
2. Chứng minh $f,g$ không có ước chung không hằng trong $\mathbb Z\lbrack x\rbrack$, nên chúng nguyên tố cùng nhau theo nghĩa gcd.
3. Khi chuyển sang $\mathbb F_3\lbrack x\rbrack$, số $3$ trở thành $0$:

$$
f=x^2+2\equiv x^2-1=(x-1)(x+1)\pmod3.
$$

Vì $g=x+1$, ta có

$$
\gcd(f,g)=x+1
$$

trong $\mathbb F_3\lbrack x\rbrack$. Do đó chúng không nguyên tố cùng nhau trên $\mathbb F_3\lbrack x\rbrack$.

---

## 35. CRT cho đa thức

### 35.1. Định lý

Cho $F$ là trường và $m_1,\ldots,m_k\in F\lbrack x\rbrack$ đôi một nguyên tố cùng nhau. Hệ

$$
P\equiv a_i\pmod{m_i},\qquad i=1,\ldots,k
$$

có nghiệm duy nhất modulo

$$
M=m_1m_2\cdots m_k.
$$

### 35.2. Công thức xây dựng

Đặt

$$
M_i=\frac M{m_i}.
$$

Dùng Euclide mở rộng tìm $N_i$ sao cho

$$
M_iN_i\equiv1\pmod{m_i}.
$$

Khi đó

$$
\boxed{
P\equiv\sum_{i=1}^k a_iM_iN_i\pmod M.
}
$$

### 35.3. Cách ghép hai phương trình

Với

$$
P\equiv a\pmod m,\qquad P\equiv b\pmod n,
$$

đặt

$$
P=a+mt.
$$

Thế vào phương trình thứ hai:

$$
mt\equiv b-a\pmod n.
$$

Tìm $m^{-1}\pmod n$ bằng Euclide mở rộng, suy ra $t$, rồi thế lại vào $P$.

Quy trình cho **Bài 3 tuần 6**:

1. Kiểm tra $\gcd(m,n)=1$ trong $\mathbb Q\lbrack x\rbrack$.
2. Chạy Euclide mở rộng để tìm nghịch đảo đa thức.
3. Dựng $P$.
4. Chia $P-a$ cho $m$, $P-b$ cho $n$ để kiểm tra phần dư bằng $0$.
5. Có thể rút gọn $P$ sao cho $\deg P<\deg(mn)$.

---

## 36. Tích chập tuyến tính và tích chập vòng

### 36.1. Tích chập tuyến tính

Với hai dãy độ dài $n$:

$$
a=(a_0,\ldots,a_{n-1}),\qquad
b=(b_0,\ldots,b_{n-1}),
$$

tích chập tuyến tính là dãy độ dài $2n-1$:

$$
d_k=\sum_{i+j=k}a_ib_j.
$$

Đây chính là hệ số của tích hai đa thức thông thường.

### 36.2. Tích chập vòng độ dài $n$

$$
\boxed{
c_k=\sum_{i=0}^{n-1}a_i b_{(k-i)\bmod n},\qquad k=0,\ldots,n-1.
}
$$

Với $n=3$:

$$
\begin{aligned}
c_0&=a_0b_0+a_1b_2+a_2b_1,\\
c_1&=a_0b_1+a_1b_0+a_2b_2,\\
c_2&=a_0b_2+a_1b_1+a_2b_0.
\end{aligned}
$$

Nếu làm trên $\mathbb F_p$, lấy từng $c_k$ modulo $p$.

Áp dụng cho **Bài 4 tuần 6**.

### 36.3. Liên hệ với đa thức modulo $x^n-1$

Mã hóa dãy thành đa thức:

$$
A(x)=a_0+a_1x+\cdots+a_{n-1}x^{n-1},
$$

$$
B(x)=b_0+b_1x+\cdots+b_{n-1}x^{n-1}.
$$

Vì

$$
x^n\equiv1\pmod{x^n-1},
$$

mọi hạng $x^{n+r}$ “quấn vòng” thành $x^r$. Do đó hệ số của

$$
C(x)=A(x)B(x)\bmod(x^n-1)
$$

chính là tích chập vòng của hai dãy hệ số.

### 36.4. Quy trình cho Bài 5 tuần 6

Trong $\mathbb F_3\lbrack x\rbrack/(x^3-1)$:

$$
x^3\equiv1,\qquad x^4\equiv x,\qquad x^5\equiv x^2,\ldots
$$

Có hai cách tương đương:

**Cách 1 - nhân rồi rút gọn**

1. Nhân $P(x)Q(x)$ như bình thường.
2. Thay $x^k$ bằng $x^{k\bmod3}$.
3. Gom hệ số cùng bậc.
4. Lấy hệ số modulo $3$.

**Cách 2 - rút gọn trước rồi tích chập vòng**

1. Rút gọn $P,Q$ modulo $x^3-1$ thành đa thức bậc dưới $3$.
2. Lập hai vector hệ số độ dài $3$.
3. Dùng công thức tích chập vòng.
4. Lấy modulo $3$.

---

## 37. Checklist tuần 6

- [ ] Bất khả quy luôn phụ thuộc vào trường/vành hệ số.
- [ ] Với đa thức bậc 2 hoặc 3 trên trường, kiểm tra nghiệm là đủ.
- [ ] Không áp dụng máy móc Bézout $Af+Bg=1$ trong $\mathbb Z\lbrack x\rbrack$.
- [ ] CRT đa thức cần các mô-đun nguyên tố cùng nhau.
- [ ] Tích chập vòng độ dài $n$ tương ứng modulo $x^n-1$.
- [ ] Trong $\mathbb F_p$, rút gọn cả số âm và hệ số lớn modulo $p$.

---

# 38. Bảng chọn công cụ theo dạng bài

| Dạng bài | Công cụ chính | Điều kiện phải kiểm tra |
|---|---|---|
| Tìm $\gcd(a,b)$ | Euclide | Số chia khác $0$ |
| Tìm $ax+by=d$ | Euclide mở rộng | $d=\gcd(a,b)$ hoặc $\gcd(a,b)\mid d$ |
| Giải $ax\equiv b\pmod n$ | gcd + nghịch đảo | $\gcd(a,n)\mid b$ |
| Tìm $a^{-1}\pmod n$ | Bézout | $\gcd(a,n)=1$ |
| Ghép nhiều đồng dư | CRT | Các mô-đun coprime, hoặc kiểm tra tương thích |
| Chứng minh là nhóm | 4 tiên đề nhóm | Đóng, kết hợp, đơn vị, nghịch đảo |
| Tìm phần tử sinh | Tính cấp | Cấp phải bằng cấp nhóm |
| Chứng minh $\mathbb Z_n$ là trường | Nghịch đảo/gcd | $n$ nguyên tố |
| Chia đa thức | Chia dài | Hệ số đầu số chia khả nghịch |
| $\gcd(f,g)$ | Euclide đa thức | Làm trên trường hệ số |
| $Pf+Qg=\gcd(f,g)$ | Euclide mở rộng | Làm trên trường hoặc miền Bézout phù hợp |
| CRT đa thức | EEA + CRT | Các đa thức mô-đun coprime |
| Tích chập vòng | Chỉ số modulo $n$ | Xác định đúng độ dài vòng |

---

# 39. Các lỗi dễ mất điểm nhất

1. Viết $\mathbb Z_n$ là nhóm nhân thay vì $\mathbb Z_n^*$.
2. Chia hai vế của đồng dư mà không kiểm tra nghịch đảo.
3. Chỉ tìm một nghiệm của $ax\equiv b\pmod n$ khi $\gcd(a,n)>1$.
4. Quên ghi nghiệm CRT theo modulo tích hoặc lcm các mô-đun.
5. Nhầm cấp nhóm với cấp phần tử.
6. Dùng $(ab)^m=a^mb^m$ trong nhóm không giao hoán.
7. Kết luận $ab=0\Rightarrow a=0$ hoặc $b=0$ trong vành có ước của không.
8. Chia đa thức trên $\mathbb Z_n\lbrack x\rbrack$ khi hệ số đầu không khả nghịch.
9. Không chuẩn hóa gcd đa thức thành monic.
10. Dùng kết quả trên $\mathbb Q\lbrack x\rbrack$ cho $\mathbb F_p\lbrack x\rbrack$ mà không tính lại modulo $p$.
11. Áp dụng Bézout $Af+Bg=1$ máy móc trong $\mathbb Z\lbrack x\rbrack$.
12. Nhầm tích chập tuyến tính với tích chập vòng.

---

# 40. Quy trình làm bài tự luận chuẩn

## 40.1. Bài tính toán

1. Ghi miền/vành/trường đang làm việc.
2. Ghi định lý hoặc điều kiện áp dụng.
3. Thực hiện từng phép biến đổi.
4. Chuẩn hóa kết quả.
5. Thay ngược để kiểm tra.

## 40.2. Bài chứng minh cấu trúc

1. Viết định nghĩa cần chứng minh.
2. Lấy các phần tử tùy ý.
3. Kiểm tra từng tiên đề, không bỏ qua tính đóng.
4. Chỉ rõ đơn vị và nghịch đảo.
5. Kết luận đúng loại cấu trúc: nhóm, vành, miền nguyên hay trường.

## 40.3. Bài chứng minh bằng định lý nhóm

1. Xác định nhóm và cấp nhóm.
2. Xác định phần tử đang xét thuộc nhóm.
3. Viết hệ quả Lagrange cần dùng.
4. Chuyển kết quả nhóm về đồng dư hoặc đẳng thức cần chứng minh.

## 40.4. Bài đa thức

1. Ghi rõ hệ số thuộc $\mathbb Z,\mathbb Q,\mathbb R$ hay $\mathbb F_p$.
2. Nếu là $\mathbb F_p$, rút gọn hệ số ngay từ đầu.
3. Kiểm tra có được phép chia không.
4. Ghi các phép chia Euclide theo thứ tự.
5. Kiểm tra bằng phép nhân và cộng đa thức.

---

# 41. Nguồn đối chiếu trong thư mục

- `Bai tap Tuan 1.pdf` đến `Bai tap tuan 6.pdf`: phạm vi và dạng bài bắt buộc.
- `Cau truc dai so co ban.pdf`: phép toán hai ngôi, nhóm, nhóm cyclic, Lagrange, vành, miền nguyên, trường.
- `Giáo trình Đại số đại cương.pdf`: nhóm, vành, trường, vành đa thức, phép chia Euclide, đa thức bất khả quy và trường hữu hạn.
- `An Introduction to Mathematical Cryptography.pdf`: gcd, số học modulo, CRT, nhóm, vành đa thức, trường hữu hạn và ứng dụng mật mã.
- `A First Course in Abstract Algebra.pdf`: số học, nhóm, vành giao hoán, đa thức, trường và thuật toán Euclide.

